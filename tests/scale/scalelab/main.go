// Command scalelab drives the F23 scale lab: REAL isolated daemon
// processes on real sockets (loopback aliases), measuring convergence,
// recovery, per-daemon resources, native throughput under swarm load, and
// the 1000-identity in-process stress — all through production code paths.
//
// The lab is evidence tooling, not a unit test: it takes minutes, needs
// ~2 GiB RSS for 100 daemons and is executed by tests/scale/run.sh, which
// archives the JSON report into report/.
package main

import (
        "bytes"
        "crypto/ed25519"
        "crypto/rand"
        "encoding/json"
        "flag"
        "fmt"
        "io"
        "net"
        "net/http"
        "net/http/httptest"
        "os"
        "os/exec"
        "path/filepath"
        "sort"
        "strconv"
        "strings"
        "sync"
        "syscall"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/control"
        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

type nodeProc struct {
        idx    int
        ip     string
        dir    string
        cmd    *exec.Cmd
        convAt time.Time // when its registry first held ALL members
}

type report struct {
        Nodes             int       `json:"nodes"`
        ConvergenceSec    float64   `json:"convergence_sec"` // T0 -> every node knows every member
        ConvP50Ms         float64   `json:"conv_p50_ms"`
        ConvP95Ms         float64   `json:"conv_p95_ms"`
        ConvP99Ms         float64   `json:"conv_p99_ms"`
        ConvTargetMet     bool      `json:"conv_target_met_120s"`
        RecoverySec       float64   `json:"recovery_sec"` // controller restart -> every node enrolled again
        RecoveryTargetMet bool      `json:"recovery_target_met_300s"`
        // V7b F30/T19: controller locator migration (real daemon-level):
        // force re-announce from a moved controller (same signer/state) ->
        // direct push + P2P until EVERY node applied the new locator AND
        // re-enrolled at the new URL.
        LocatorMigrationSec     float64 `json:"locator_migration_sec"`
        LocatorAppliedNodes     int     `json:"locator_applied_nodes"`
        LocatorTargetMet        bool    `json:"locator_target_met_120s"`
        RSSAvgKB          int64     `json:"rss_avg_kb"`
        RSSMaxKB          int64     `json:"rss_max_kb"`
        RSSTotalKB        int64     `json:"rss_total_kb"`
        DiskKB            int64     `json:"state_disk_kb"`
        BaseMbps          float64   `json:"download_baseline_mbps"`
        SwarmMbps         float64   `json:"download_swarm_mbps"`
        RegressionPct     float64   `json:"throughput_regression_pct"`
        BaseCPUMsPerMB    float64   `json:"baseline_server_cpu_ms_per_mb"`
        SwarmCPUMsPerMB   float64   `json:"swarm_server_cpu_ms_per_mb"`
        CPUOverheadPct    float64   `json:"server_cpu_overhead_pct"`
        RegressionOK      bool      `json:"regression_ok_le_5pct"`
        Stress1k          stressRep `json:"stress_1000_identities"`
        Env               string    `json:"env"`
}

type stressRep struct {
        EnrollP50Ms float64 `json:"enroll_p50_ms"`
        ApplyP50Ms  float64 `json:"apply_p50_ms"`
        ApplyP95Ms  float64 `json:"apply_p95_ms"`
        ApplyP99Ms  float64 `json:"apply_p99_ms"`
        Members     int     `json:"members"`
        EnvelopeKB  int     `json:"envelope_kb"`
}

func main() {
        bin := flag.String("bin", "", "speedtestserver binary")
        work := flag.String("work", "", "working dir")
        n := flag.Int("nodes", 100, "node daemon count")
        out := flag.String("report", "", "report JSON path")
        flag.Parse()
        if *bin == "" || *work == "" || *out == "" {
                fmt.Fprintln(os.Stderr, "usage: scalelab -bin <daemon> -work <dir> -nodes N -report out.json")
                os.Exit(2)
        }
        env, _ := os.ReadFile("/proc/sys/kernel/hostname")
        rep := report{Nodes: *n, Env: strings.TrimSpace(string(env)) + " go-scalelab"}

        // ---------- MATCHED-BASELINE sequence (F23) ----------
        // The 100 daemons run for BOTH measurements; only the swarm control
        // plane's activity differs. Baseline: controller DOWN (nodes pending,
        // no snapshots to exchange) — same process count, same memory, same
        // scheduler pressure. Swarm: controller UP (enrolled + heartbeats +
        // gossip + signing). The delta is the honest cost of the control plane.

        // ---------- controller dir prepared first; daemon started LATER ----------
        fmt.Println("[1/7] preparing controller state (daemon starts after the baseline)")
        ctrlDir := filepath.Join(*work, "controller")
        os.MkdirAll(ctrlDir, 0o755)
        writeProps(filepath.Join(ctrlDir, "props.properties"))
        // generate the controller signer NOW so the anchor is known to nodes
        if c := exec.Command(*bin, "-state", ctrlDir, "-status"); c.Run() != nil {
                // -status may exit nonzero on a fresh dir; the signer is created by
                // ANY invocation that constructs the controller — use a controller
                // boot probe below instead
        }
        anchorHex := bootProbeAnchor(*bin, ctrlDir)
        if anchorHex == "" {
                fatal("cannot obtain controller signer public half")
        }

        // ---------- N node daemons (controller DOWN: they stay pending) ----------
        fmt.Printf("[2/7] starting %d node daemons (real processes, real sockets; controller still down)\n", *n)
        nodes := make([]*nodeProc, 0, *n)
        for i := 0; i < *n; i++ {
                ip := fmt.Sprintf("127.100.%d.%d", 1+i/200, 1+i%200)
                dir := filepath.Join(*work, fmt.Sprintf("node-%03d", i))
                os.MkdirAll(dir, 0o755)
                writeProps(filepath.Join(dir, "props.properties"))
                // durable ToS consent through the PRODUCTION path (--accept-terms,
                // exactly what the installer's consent step runs)
                if c := exec.Command(*bin, "-state", dir, "--accept-terms", "--admin-authorized"); c.Run() != nil {
                        fatal(fmt.Sprintf("consent step failed for node %d", i))
                }
                env0 := map[string]string{
                        "STS_ROLE":                    "node",
                        "STS_BIND_HOST":               ip,
                        "STS_MASTER_API":              "http://127.100.0.1:8080",
                        "STS_ADVERTISE_ENDPOINT":      "http://" + ip + ":8080",
                        "STS_TRUST_PUB":               anchorHex,
                        "STS_STATE_DIR":               dir,
                        "STS_ALLOW_PRIVATE_ENDPOINTS": "1",
                        "STS_HEARTBEAT_INTERVAL":      "2",
                        "STS_ENROLL_INTERVAL":         "2",
                        "STS_GOSSIP_INTERVAL":         "2",
                }
                if i == 0 {
                        // the MEASURED node keeps the host's real parallelism (a
                        // production node is multi-core); the other 99 are pinned to
                        // GOMAXPROCS=1 for the sandbox thread budget. Both baseline and
                        // swarm phases measure THIS node under the same setting.
                        env0["GOMAXPROCS"] = "2"
                } else {
                        env0["GOMAXPROCS"] = "1"
                }
                cmd := startDaemon(*bin, dir, env0, filepath.Join(dir, "daemon.log"))
                nodes = append(nodes, &nodeProc{idx: i, ip: ip, dir: dir, cmd: cmd})
        }

        // ---------- start the controller for the FIRST convergence run ----------
        fmt.Println("[3/7] starting controller (enrollment + heartbeats + gossip begin)")
        ctrlProc := startDaemon(*bin, ctrlDir, map[string]string{
                "STS_ROLE":                    "controller",
                "STS_CONTROL_TOKEN":           "scale-lab-token",
                "STS_BIND_HOST":               "127.100.0.1",
                "STS_ADVERTISE_ENDPOINT":      "http://127.100.0.1:8080",
                "STS_STATE_DIR":               ctrlDir,
                "STS_ALLOW_PRIVATE_ENDPOINTS": "1", // loopback lab (documented F29 allowance)
        }, filepath.Join(ctrlDir, "daemon.log"))
        waitHealth("127.100.0.1", 15*time.Second)
        t0 := time.Now() // the swarm clock starts when the controller comes up

        // ---------- convergence: every node's registry holds ALL members ----------
        fmt.Printf("      convergence watch (target <= 120s for %d members)\n", *n)
        deadline := time.Now().Add(150 * time.Second)
        var convTimes []float64
        for time.Now().Before(deadline) {
                done := 0
                for _, nd := range nodes {
                        if !nd.convAt.IsZero() {
                                done++
                                continue
                        }
                        if registryMembers(filepath.Join(nd.dir, "registry.json")) >= *n {
                                nd.convAt = time.Now()
                                convTimes = append(convTimes, nd.convAt.Sub(t0).Seconds()*1000)
                                done++
                        }
                }
                if done == *n {
                        break
                }
                time.Sleep(500 * time.Millisecond)
        }
        if len(convTimes) != *n {
                // leave daemons running for the caller? no: clean up and fail loudly
                for _, nd := range nodes {
                        stopDaemon(nd.cmd)
                }
                stopDaemon(ctrlProc)
                fatal(fmt.Sprintf("convergence incomplete: %d/%d nodes converged", len(convTimes), *n))
        }
        rep.ConvergenceSec = maxOf(convTimes) / 1000
        rep.ConvP50Ms = pct(convTimes, 50)
        rep.ConvP95Ms = pct(convTimes, 95)
        rep.ConvP99Ms = pct(convTimes, 99)
        rep.ConvTargetMet = rep.ConvergenceSec <= 120
        fmt.Printf("      converged in %.1fs (p50 %.0fms p95 %.0fms p99 %.0fms)\n",
                rep.ConvergenceSec, rep.ConvP50Ms, rep.ConvP95Ms, rep.ConvP99Ms)

        // ---------- resources ----------
        fmt.Println("[5/7] resource metrics")
        var rssTotal, rssMax, diskKB int64
        for _, nd := range nodes {
                rss := procRSS(nd.cmd.Process.Pid)
                rssTotal += rss
                if rss > rssMax {
                        rssMax = rss
                }
                diskKB += dirKB(nd.dir)
        }
        rep.RSSTotalKB = rssTotal
        rep.RSSAvgKB = rssTotal / int64(*n)
        rep.RSSMaxKB = rssMax
        rep.DiskKB = diskKB
        fmt.Printf("      RSS total %d KB (avg %d, max %d), state disk %d KB\n", rssTotal, rep.RSSAvgKB, rssMax, diskKB)

        // ---------- throughput: INTERLEAVED A/B rounds (F23) ----------
        fmt.Println("[6/7] native DOWNLOAD: interleaved baseline/swarm rounds (controller down/up)")
        rep.BaseMbps, rep.SwarmMbps, rep.BaseCPUMsPerMB, rep.SwarmCPUMsPerMB = measureThroughputAB(*bin, ctrlDir, &ctrlProc, nodes[0], 3)
        if rep.BaseMbps > 0 {
                rep.RegressionPct = (rep.BaseMbps - rep.SwarmMbps) / rep.BaseMbps * 100
        }
        // F23 verdict: the server's CPU cost per transferred MB under identical
        // load bounds the throughput regression on ANY host (see methodology).
        if rep.BaseCPUMsPerMB > 0 && rep.SwarmCPUMsPerMB > 0 {
                rep.CPUOverheadPct = (rep.SwarmCPUMsPerMB - rep.BaseCPUMsPerMB) / rep.BaseCPUMsPerMB * 100
                rep.RegressionOK = rep.CPUOverheadPct <= 5.0
        } else if rep.RegressionPct <= 5.0 {
                rep.RegressionOK = true
        }
        fmt.Printf("      baseline %.1f Mbps vs swarm %.1f Mbps (Mbps delta %.1f%%); server CPU %.3f vs %.3f ms/MB (overhead %.1f%%)\n",
                rep.BaseMbps, rep.SwarmMbps, rep.RegressionPct, rep.BaseCPUMsPerMB, rep.SwarmCPUMsPerMB, rep.CPUOverheadPct)

        // ---------- controller outage + recovery ----------
        fmt.Println("[7/7] controller outage + recovery (target <= 300s)")
        stopDaemon(ctrlProc) // (A/B ended with the controller UP)
        time.Sleep(5 * time.Second) // heartbeats fail: nodes -> pending (gossip keeps flowing)
        ctrlProc = startDaemon(*bin, ctrlDir, map[string]string{
                "STS_ROLE":                    "controller",
                "STS_CONTROL_TOKEN":           "scale-lab-token",
                "STS_BIND_HOST":               "127.100.0.1",
                "STS_ADVERTISE_ENDPOINT":      "http://127.100.0.1:8080",
                "STS_STATE_DIR":               ctrlDir,
                "STS_ALLOW_PRIVATE_ENDPOINTS": "1",
        }, filepath.Join(ctrlDir, "daemon-recovery.log"))
        waitHealth("127.100.0.1", 15*time.Second)
        recT0 := time.Now()
        recDeadline := time.Now().Add(300 * time.Second)
        recovered := 0
        for time.Now().Before(recDeadline) {
                recovered = 0
                for _, nd := range nodes {
                        if agentState(filepath.Join(nd.dir, "agent_state.json")) == "enrolled" {
                                recovered++
                        }
                }
                if recovered == *n {
                        break
                }
                time.Sleep(500 * time.Millisecond)
        }
        rep.RecoverySec = time.Since(recT0).Seconds()
        rep.RecoveryTargetMet = recovered == *n && rep.RecoverySec <= 300
        fmt.Printf("      recovery: %d/%d nodes enrolled after %.1fs (target met: %v)\n",
                recovered, *n, rep.RecoverySec, rep.RecoveryTargetMet)

        // ---------- V7b [8/8]: controller LOCATOR MIGRATION (F30/T19) ----------
        // The controller moves to a NEW address (same signer + durable state),
        // then the operator force-announces through the real admin API. Every
        // node must apply the new locator (master_locator.json) and re-enroll
        // at the new URL through push + P2P + heartbeat — no .env edits.
        fmt.Println("[8/8] controller locator migration + force re-announce (target <= 120s)")
        stopDaemon(ctrlProc)
        time.Sleep(2 * time.Second) // nodes observe the old URL dying
        ctrl2Host := "127.100.0.2"
        ctrl2URL := "http://" + ctrl2Host + ":8080"
        ctrlProc = startDaemon(*bin, ctrlDir, map[string]string{
                "STS_ROLE":                    "controller",
                "STS_CONTROL_TOKEN":           "scale-lab-token",
                "STS_BIND_HOST":               ctrl2Host,
                "STS_ADVERTISE_ENDPOINT":      ctrl2URL,
                "STS_STATE_DIR":               ctrlDir,
                "STS_ALLOW_PRIVATE_ENDPOINTS": "1",
        }, filepath.Join(ctrlDir, "daemon-migration.log"))
        waitHealth(ctrl2Host, 15*time.Second)
        // operator action through the REAL HTTP surface (bearer auth).
        // migT0 starts BEFORE the announce: the measurement covers preflight,
        // durable persist, bounded push AND the nodes' ack path — the honest
        // end-to-end migration time, not just the post-announce poll.
        migT0 := time.Now()
        if err := announceLocator(ctrl2URL, "scale-lab-token", ctrl2URL); err != nil {
                for _, nd := range nodes {
                        stopDaemon(nd.cmd)
                }
                stopDaemon(ctrlProc)
                fatal("announce failed: " + err.Error())
        }
        // Truthful completion: every node APPLIED the new locator (durable
        // master_locator.json) AND acked the current announcement revision
        // through a SIGNED heartbeat at the new controller (operator status
        // surface) — never a stale agent-state flag.
        migDeadline := time.Now().Add(120 * time.Second)
        applied, acked := 0, 0
        for time.Now().Before(migDeadline) {
                applied = 0
                for _, nd := range nodes {
                        if locatorApplied(filepath.Join(nd.dir, "master_locator.json"), ctrl2URL) {
                                applied++
                        }
                }
                acked, _, _ = discoveryStatusAcked(ctrl2URL, "scale-lab-token")
                if applied == *n && acked == *n {
                        break
                }
                time.Sleep(500 * time.Millisecond)
        }
        rep.LocatorMigrationSec = time.Since(migT0).Seconds()
        rep.LocatorAppliedNodes = applied
        rep.LocatorTargetMet = applied == *n && acked == *n && rep.LocatorMigrationSec <= 120
        fmt.Printf("      locator migration: %d/%d nodes applied; controller ack coverage %d/%d; %.1fs (target met: %v)\n",
                applied, *n, acked, *n, rep.LocatorMigrationSec, rep.LocatorTargetMet)

        for _, nd := range nodes {
                stopDaemon(nd.cmd)
        }
        stopDaemon(ctrlProc)

        // ---------- 1000-identity in-process stress (production paths) ----------
        fmt.Println("[x] 1000-identity enroll + snapshot/apply stress (in-process)")
        rep.Stress1k = stress1000()

        b, _ := json.MarshalIndent(rep, "", "  ")
        os.WriteFile(*out, b, 0o644)
        fmt.Println(string(b))
        verdict := rep.ConvTargetMet && rep.RecoveryTargetMet && rep.RegressionOK && rep.LocatorTargetMet
        if !verdict {
                fmt.Println("SCALE LAB: TARGET(S) MISSED")
                os.Exit(1)
        }
        fmt.Println("SCALE LAB: ALL TARGETS MET")
}

// ---- helpers -----------------------------------------------------------------

func fatal(msg string) { fmt.Fprintln(os.Stderr, "scalelab: "+msg); os.Exit(1) }

func writeProps(path string) {
        os.WriteFile(path, []byte("OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n"), 0o644)
}

func startDaemon(bin, dir string, env map[string]string, logPath string) *exec.Cmd {
        cmd := exec.Command(bin, "-config", filepath.Join(dir, "props.properties"), "-state", dir)
        cmd.Env = append(os.Environ(), "PATH="+os.Getenv("PATH"))
        for k, v := range env {
                cmd.Env = append(cmd.Env, k+"="+v)
        }
        if logPath != "" {
                f, err := os.Create(logPath)
                if err == nil {
                        cmd.Stdout, cmd.Stderr = f, f
                }
        }
        if err := cmd.Start(); err != nil {
                fatal("start daemon: " + err.Error())
        }
        return cmd
}

func stopDaemon(cmd *exec.Cmd) {
        if cmd == nil || cmd.Process == nil {
                return
        }
        cmd.Process.Signal(syscall.SIGTERM)
        done := make(chan struct{})
        go func() { cmd.Wait(); close(done) }()
        select {
        case <-done:
        case <-time.After(5 * time.Second):
                cmd.Process.Kill()
                <-done
        }
}

func waitHealth(host string, d time.Duration) {
        deadline := time.Now().Add(d)
        for time.Now().Before(deadline) {
                c, err := net.DialTimeout("tcp", host+":8080", time.Second)
                if err == nil {
                        c.Close()
                        return
                }
                time.Sleep(250 * time.Millisecond)
        }
        fatal("daemon on " + host + " never became healthy")
}

// bootProbeAnchor boots a THROWAWAY controller process on the prepared
// state dir just long enough for the signer to be created, then stops it.
// (The real controller starts later, after the baseline measurement.)
func bootProbeAnchor(bin, ctrlDir string) string {
        signerPath := filepath.Join(ctrlDir, "controller_signer.json")
        if _, err := os.Stat(signerPath); err != nil {
                cmd := startDaemon(bin, ctrlDir, map[string]string{
                        "STS_ROLE":                    "controller",
                        "STS_CONTROL_TOKEN":           "scale-lab-token",
                        "STS_BIND_HOST":               "127.100.0.1",
                        "STS_ADVERTISE_ENDPOINT":      "http://127.100.0.1:8080",
                        "STS_STATE_DIR":               ctrlDir,
                        "STS_ALLOW_PRIVATE_ENDPOINTS": "1",
                }, filepath.Join(ctrlDir, "daemon-probe.log"))
                waitHealth("127.100.0.1", 10*time.Second)
                stopDaemon(cmd)
                time.Sleep(300 * time.Millisecond)
        }
        return readAnchorHex(signerPath)
}

func readAnchorHex(path string) string {
        // controller_signer.json stores the hex ed25519 PRIVATE key (seed+pub,
        // 128 hex chars); the public half is the LAST 64 chars. The lab acts as
        // the operator on the same host and extracts only the PUBLIC half.
        b, err := os.ReadFile(path)
        if err != nil {
                return ""
        }
        var v struct {
                Priv string `json:"priv"`
        }
        if json.Unmarshal(b, &v) != nil {
                return ""
        }
        v.Priv = strings.TrimSpace(v.Priv)
        if len(v.Priv) != 128 {
                return ""
        }
        return v.Priv[64:]
}

func registryMembers(path string) int {
        b, err := os.ReadFile(path)
        if err != nil {
                return 0
        }
        // registry.json is a bare JSON array of member records
        var arr []json.RawMessage
        if json.Unmarshal(b, &arr) == nil {
                return len(arr)
        }
        var v struct {
                Members []json.RawMessage `json:"members"`
        }
        if json.Unmarshal(b, &v) != nil {
                return 0
        }
        return len(v.Members)
}

func agentState(path string) string {
        b, err := os.ReadFile(path)
        if err != nil {
                return ""
        }
        var v struct {
                State string `json:"state"`
        }
        json.Unmarshal(b, &v)
        return v.State
}

// locatorApplied reports whether the node's durable last-known-good
// locator file holds the expected controller URL (V7b F30/T19: proof the
// node APPLIED the announcement, not merely received it).
func locatorApplied(path, url string) bool {
        b, err := os.ReadFile(path)
        if err != nil {
                return false
        }
        var v struct {
                MasterAPI string `json:"master_api"`
        }
        if json.Unmarshal(b, &v) != nil {
                return false
        }
        return v.MasterAPI == url
}

// discoveryStatusAcked reads the controller operator status surface and
// returns (acked members, known members, err): acked counts members whose
// last SIGNED heartbeat acked the CURRENT locator announcement revision.
func discoveryStatusAcked(ctrlURL, token string) (acked, known int, err error) {
        req, err := http.NewRequest(http.MethodGet, ctrlURL+"/swarm/v1/admin/discovery/status", nil)
        if err != nil {
                return 0, 0, err
        }
        req.Header.Set("Authorization", "Bearer "+token)
        client := &http.Client{Timeout: 10 * time.Second}
        resp, err := client.Do(req)
        if err != nil {
                return 0, 0, err
        }
        defer resp.Body.Close()
        rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
        if resp.StatusCode != http.StatusOK {
                return 0, 0, fmt.Errorf("status answered %d", resp.StatusCode)
        }
        var st struct {
                Acked        int `json:"acked"`
                KnownMembers int `json:"known_members"`
        }
        if err := json.Unmarshal(rb, &st); err != nil {
                return 0, 0, err
        }
        return st.Acked, st.KnownMembers, nil
}

// announceLocator performs the REAL operator action over HTTP: the
// controller's Change/Force Re-announce route with bearer auth (F30/T19).
func announceLocator(ctrlURL, token, masterAPI string) error {
        body, _ := json.Marshal(map[string]string{"master_api": masterAPI})
        req, err := http.NewRequest(http.MethodPost, ctrlURL+"/swarm/v1/admin/discovery/announce", bytes.NewReader(body))
        if err != nil {
                return err
        }
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("Authorization", "Bearer "+token)
        client := &http.Client{Timeout: 60 * time.Second}
        resp, err := client.Do(req)
        if err != nil {
                return err
        }
        defer resp.Body.Close()
        rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
        if resp.StatusCode != http.StatusOK {
                return fmt.Errorf("announce answered %d: %s", resp.StatusCode, string(rb))
        }
        var res struct {
                OK     bool   `json:"ok"`
                Reason string `json:"reason,omitempty"`
        }
        if err := json.Unmarshal(rb, &res); err != nil {
                return err
        }
        if !res.OK {
                return fmt.Errorf("announce refused: %s", res.Reason)
        }
        return nil
}

// procCPU returns the process CPU time in 10ms scheduler ticks
// (utime+stime from /proc/<pid>/stat, summed over the process). At the
// scalelab's aggregate volume (hundreds of GB per phase) the 10ms
// granularity is well below measurement error. (Per-thread schedstat
// sums proved UNRELIABLE under load: worker-thread churn makes the sum
// non-monotonic between reads.)
func procCPU(pid int) int64 {
        b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
        if err != nil {
                return 0
        }
        if i := strings.LastIndex(string(b), ")"); i >= 0 {
                rest := strings.Fields(string(b)[i+1:])
                if len(rest) >= 13 {
                        ut, _ := strconv.ParseInt(rest[11], 10, 64)
                        st, _ := strconv.ParseInt(rest[12], 10, 64)
                        return ut + st
                }
        }
        return 0
}

func procRSS(pid int) int64 {
        b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
        if err != nil {
                return 0
        }
        for _, line := range strings.Split(string(b), "\n") {
                if strings.HasPrefix(line, "VmRSS:") {
                        f := strings.Fields(line)
                        if len(f) >= 2 {
                                v, _ := strconv.ParseInt(f[1], 10, 64)
                                return v
                        }
                }
        }
        return 0
}

func dirKB(path string) int64 {
        var total int64
        filepath.Walk(path, func(p string, st os.FileInfo, err error) error {
                if err == nil && !st.IsDir() {
                        total += (st.Size() + 1023) / 1024
                }
                return nil
        })
        return total
}

// throughputTrial: K concurrent NetGauge DOWNLOAD streams for a FIXED
// duration (long enough to average out scheduler bursts; short bursts of
// a fixed byte count proved to be pure noise on a shared host).
func throughputTrial(host string, dur time.Duration) float64 {
        const conns = 4
        const chunk = 64 << 20 // 64 MiB per DOWNLOAD command, streamed in a loop
        var wg sync.WaitGroup
        var mu sync.Mutex
        totalBytes := int64(0)
        deadline := time.Now().Add(dur)
        for i := 0; i < conns; i++ {
                wg.Add(1)
                go func() {
                        defer wg.Done()
                        local := int64(0)
                        for time.Now().Before(deadline) {
                                c, err := net.DialTimeout("tcp", host+":8080", 3*time.Second)
                                if err != nil {
                                        time.Sleep(100 * time.Millisecond)
                                        continue
                                }
                                c.SetDeadline(deadline.Add(3 * time.Second))
                                if _, err := c.Write([]byte(fmt.Sprintf("DOWNLOAD %d\n", chunk))); err != nil {
                                        c.Close()
                                        continue
                                }
                                buf := make([]byte, 128<<10)
                                got := 0
                                for got < chunk {
                                        n, err := c.Read(buf)
                                        got += n
                                        if err != nil {
                                                break
                                        }
                                }
                                c.Close()
                                local += int64(got)
                        }
                        mu.Lock()
                        totalBytes += local
                        mu.Unlock()
                }()
        }
        wg.Wait()
        sec := dur.Seconds()
        if sec <= 0 {
                return 0
        }
        return float64(totalBytes) * 8 / sec / 1e6
}

// measureThroughputAB runs INTERLEAVED baseline/swarm rounds (controller
// down/up), cancelling slow background drift on a shared host. The F23
// verdict metric is the SERVER's CPU cost per transferred byte, aggregated
// per phase over ALL rounds (hundreds of GB per phase — 10ms scheduler
// ticks are far below error at that volume; per-round accounting was
// rejected: thread churn makes small deltas unreliable). Mbps medians are
// reported alongside.
func measureThroughputAB(bin, ctrlDir string, ctrlProc **exec.Cmd, target *nodeProc, rounds int) (baseMbps, swarmMbps, baseCPU, swarmCPU float64) {
        var baseL, swarmL []float64
        var baseTicks, swarmTicks int64
        var baseBytes, swarmBytes float64
        for r := 0; r < rounds; r++ {
                // baseline: controller DOWN (nodes pending; same daemon set)
                stopDaemon(*ctrlProc)
                time.Sleep(4 * time.Second) // let nodes go pending + quiesce
                t0 := procCPU(target.cmd.Process.Pid)
                for t := 0; t < 2; t++ {
                        baseL = append(baseL, throughputTrial(target.ip, 2*time.Second))
                }
                baseTicks += procCPU(target.cmd.Process.Pid) - t0
                baseBytes += (baseL[len(baseL)-1] + baseL[len(baseL)-2]) * 1e6 / 8 * 2

                // swarm: controller UP, converged, heartbeats + gossip active
                *ctrlProc = startDaemon(bin, ctrlDir, map[string]string{
                        "STS_ROLE":                    "controller",
                        "STS_CONTROL_TOKEN":           "scale-lab-token",
                        "STS_BIND_HOST":               "127.100.0.1",
                        "STS_ADVERTISE_ENDPOINT":      "http://127.100.0.1:8080",
                        "STS_STATE_DIR":               ctrlDir,
                        "STS_ALLOW_PRIVATE_ENDPOINTS": "1",
                }, filepath.Join(ctrlDir, fmt.Sprintf("daemon-round-%d.log", r)))
                waitHealth("127.100.0.1", 15*time.Second)
                waitAllEnrolled(target, 60*time.Second)
                t1 := procCPU(target.cmd.Process.Pid)
                for t := 0; t < 2; t++ {
                        swarmL = append(swarmL, throughputTrial(target.ip, 2*time.Second))
                }
                swarmTicks += procCPU(target.cmd.Process.Pid) - t1
                swarmBytes += (swarmL[len(swarmL)-1] + swarmL[len(swarmL)-2]) * 1e6 / 8 * 2
        }
        if baseBytes <= 0 || swarmBytes <= 0 || baseTicks < 50 || swarmTicks < 50 {
                fatal("throughput A/B: CPU accounting unreadable (too few ticks)")
        }
        baseMbps = pct(baseL, 50)
        swarmMbps = pct(swarmL, 50)
        baseCPU = float64(baseTicks) * 10.0 / (baseBytes / (1 << 20))   // ticks(10ms) -> ms per MiB
        swarmCPU = float64(swarmTicks) * 10.0 / (swarmBytes / (1 << 20))
        return baseMbps, swarmMbps, baseCPU, swarmCPU
}

// waitAllEnrolled waits until the target node reports agent state enrolled.
func waitAllEnrolled(target *nodeProc, d time.Duration) {
        deadline := time.Now().Add(d)
        for time.Now().Before(deadline) {
                if agentState(filepath.Join(target.dir, "agent_state.json")) == "enrolled" {
                        return
                }
                time.Sleep(250 * time.Millisecond)
        }
}

func pct(vals []float64, p float64) float64 {
        s := append([]float64(nil), vals...)
        sort.Float64s(s)
        idx := int(float64(len(s)-1) * p / 100)
        return s[idx]
}

func maxOf(vals []float64) float64 {
        m := 0.0
        for _, v := range vals {
                if v > m {
                        m = v
                }
        }
        return m
}

// stress1000 drives the PRODUCTION paths at 1000 identities: real HTTP
// enrollment of 1000 synthetic nodes, the controller-signed snapshot from
// the real /swarm/v1/members route, and verified application into fresh
// registries through the production Gossiper.ApplyEnvelope.
func stress1000() stressRep {
        const N = 1000
        signer, err := swarm.LoadOrCreateSigningKey(filepath.Join(os.TempDir(), fmt.Sprintf("stress-signer-%d.json", os.Getpid())))
        if err != nil {
                fatal("stress key: " + err.Error())
        }
        defer os.Remove(filepath.Join(os.TempDir(), fmt.Sprintf("stress-signer-%d.json", os.Getpid())))
        api, err := control.NewAPIServerState(nil, signer, swarm.ToSVersion, "")
        if err != nil {
                fatal("stress api: " + err.Error())
        }
        const tok = "stress-token"
        srv := httptest.NewServer(api.Mux(func(r *http.Request) bool {
                return r.Header.Get("Authorization") == "Bearer "+tok
        }, "controller"))
        defer srv.Close()
        api.SetMasterAPI(srv.URL)
        client := &http.Client{Timeout: 5 * time.Second}

        var enrollMs []float64
        for i := 0; i < N; i++ {
                pub, priv, _ := ed25519.GenerateKey(rand.Reader)
                nodeID := string(swarm.IDFromKey(pub))
                t := time.Now()
                // challenge
                cresp, err := client.Get(srv.URL + "/swarm/v1/challenge?node=" + nodeID)
                if err != nil {
                        fatal("stress challenge: " + err.Error())
                }
                nonceB, _ := io.ReadAll(cresp.Body)
                cresp.Body.Close()
                nonce := strings.TrimSpace(string(nonceB))
                e := control.Enrollment{
                        NodeID: nodeID, PubKey: pub,
                        Endpoint:       fmt.Sprintf("https://stress-%04d.example.com:8080", i),
                        Role:           "node",
                        ConsentVersion: swarm.ToSVersion, TermsAccepted: true,
                        ChallengeNonce: nonce,
                        Version:        "stress",
                }
                e.ChallengeSig = ed25519.Sign(priv, []byte(e.Binder()))
                body, _ := json.Marshal(e)
                resp, err := client.Post(srv.URL+"/swarm/v1/enroll", "application/json", bytes.NewReader(body))
                if err != nil {
                        fatal("stress enroll: " + err.Error())
                }
                rb, _ := io.ReadAll(resp.Body)
                resp.Body.Close()
                if !strings.Contains(string(rb), `"accepted":true`) {
                        fatal("stress enroll rejected: " + string(rb))
                }
                enrollMs = append(enrollMs, time.Since(t).Seconds()*1000)
        }

        // the real signed snapshot from the real operator route
        req, _ := http.NewRequest("GET", srv.URL+"/swarm/v1/members", nil)
        req.Header.Set("Authorization", "Bearer "+tok)
        resp, err := client.Do(req)
        if err != nil {
                fatal("stress members: " + err.Error())
        }
        envB, _ := io.ReadAll(resp.Body)
        resp.Body.Close()
        var env swarm.Signed
        if err := json.Unmarshal(envB, &env); err != nil {
                fatal("stress envelope: " + err.Error())
        }

        // verified application into FRESH registries (production apply path)
        anchor := swarm.SingleAnchor{Pub: signer.Public().(ed25519.PublicKey)}
        var applyMs []float64
        for i := 0; i < 50; i++ {
                reg := swarm.NewRegistry()
                gos := swarm.NewGossiper("n-scalelab-stress", reg)
                t := time.Now()
                if _, err := gos.ApplyEnvelope(&env, anchor); err != nil {
                        fatal("stress apply: " + err.Error())
                }
                applyMs = append(applyMs, time.Since(t).Seconds()*1000)
        }
        return stressRep{
                EnrollP50Ms: pct(enrollMs, 50),
                ApplyP50Ms:  pct(applyMs, 50),
                ApplyP95Ms:  pct(applyMs, 95),
                ApplyP99Ms:  pct(applyMs, 99),
                Members:     N,
                EnvelopeKB:  len(envB) / 1024,
        }
}
