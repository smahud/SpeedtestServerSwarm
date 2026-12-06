package swarm_test

// V7b F31/T20: authenticated/auditable Guest registration on the controller
// (POST /swarm/v1/admin/guests) and the guest-provision installer script's
// fail-closed argument validation.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/control"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

func TestV7bGuestRegistrationApproveRevoke(t *testing.T) {
	ctrlDir := t.TempDir()
	srvA, apiA, anchor := v7bController(t, ctrlDir)
	_ = anchor

	// an approved guest must be public HTTPS
	bad := apiA.ApproveGuests(context.Background(), control.GuestsRequest{
		Approve: []string{"http://insecure.example.com"},
	})
	if bad.OK {
		t.Fatalf("http guest URL approved: %+v", bad)
	}
	if got := apiA.DiscoveryStatus().Guests; len(got) != 0 {
		t.Fatalf("refused approval changed the guest list: %v", got)
	}

	good := apiA.ApproveGuests(context.Background(), control.GuestsRequest{
		Approve: []string{"https://guest-one.example.workers.dev"},
	})
	if !good.OK {
		t.Fatalf("approval failed: %+v", good)
	}
	if len(good.Guests) != 1 {
		t.Fatalf("guest list after approval: %v", good.Guests)
	}
	// approval advanced the locator revision (signed propagation trigger)
	if good.LocatorRev <= 1 {
		t.Fatalf("approval did not re-announce (rev %d)", good.LocatorRev)
	}

	// durability: a restarted controller keeps the approved list
	apiB, err := control.NewAPIServerState(nil, v7bSignerOf(t, ctrlDir, anchor), swarm.ToSVersion, ctrlDir)
	if err != nil {
		t.Fatal(err)
	}
	srvB := httptest.NewServer(apiB.Mux(func(*http.Request) bool { return true }, "controller"))
	t.Cleanup(srvB.Close)
	apiB.SetMasterAPI(srvB.URL)
	if got := apiB.DiscoveryStatus().Guests; len(got) != 1 || got[0] != "https://guest-one.example.workers.dev" {
		t.Fatalf("approved guest list not durable across restart: %v", got)
	}

	// revoke removes it and re-announces
	rev := apiB.ApproveGuests(context.Background(), control.GuestsRequest{
		Revoke: []string{"https://guest-one.example.workers.dev"},
	})
	if !rev.OK || len(rev.Guests) != 0 {
		t.Fatalf("revoke failed: %+v", rev)
	}

	// the HTTP route: auth-fail closed (401) without the operator token
	muxClosed := apiB.Mux(nil, "controller")
	srvClosed := httptest.NewServer(muxClosed)
	t.Cleanup(srvClosed.Close)
	resp, err := http.Post(srvClosed.URL+"/swarm/v1/admin/guests", "application/json",
		bytes.NewReader([]byte(`{"approve":["https://x.example.workers.dev"]}`)))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("guest registration without operator auth answered %d (want 401)", resp.StatusCode)
	}

	// the HTTP route with open auth: refuse an invalid URL (400)
	mux := apiB.Mux(func(*http.Request) bool { return true }, "controller")
	srvOpen := httptest.NewServer(mux)
	t.Cleanup(srvOpen.Close)
	resp2, err := http.Post(srvOpen.URL+"/swarm/v1/admin/guests", "application/json",
		bytes.NewReader([]byte(`{"approve":["ftp://bad.example"]}`)))
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != 400 {
		t.Fatalf("invalid guest URL answered %d (want 400)", resp2.StatusCode)
	}
	_ = srvA
}

func TestV7bGuestProvisionScriptFailClosed(t *testing.T) {
	// run the script from the repository root with a controlled PATH so it
	// cannot pick up a real npx, and WITHOUT Cloudflare credentials: it must
	// refuse before touching anything.
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// internal/swarm -> repository root
	root = filepath.Dir(filepath.Dir(root))
	script := filepath.Join(root, "installer", "guest-provision.sh")
	if _, err := os.Stat(script); err != nil {
		t.Skipf("script not found at %s (unusual checkout layout)", script)
	}

	run := func(env []string, args ...string) (string, error) {
		cmd := exec.Command("bash", append([]string{script}, args...)...)
		cmd.Env = env
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	cleanEnv := []string{"PATH=/usr/bin:/bin", "HOME=" + t.TempDir()}

	// 1. no credentials + no trust key: refused
	out, err := run(cleanEnv, "--dry-run")
	if err == nil {
		t.Fatalf("dry-run without STS_TRUST_PUB succeeded: %s", out)
	}
	if !strings.Contains(out, "STS_TRUST_PUB") {
		t.Fatalf("refusal reason not the missing trust key: %s", out)
	}

	// 2. a valid 64-hex trust key with an origin passes validation
	out, err = run(cleanEnv, "--dry-run", "--trust-pub", strings.Repeat("ab", 32),
		"--origin", "https://controller.example.com:8080")
	if err != nil {
		t.Fatalf("64-hex trust key refused unexpectedly: %s", out)
	}

	// 3. non-hex trust key: refused
	out, err = run(cleanEnv, "--dry-run", "--trust-pub", "not-hex-at-all")
	if err == nil {
		t.Fatalf("non-hex trust key accepted: %s", out)
	}

	// 4. trust key but no origin: refused
	out, err = run(cleanEnv, "--dry-run", "--trust-pub", strings.Repeat("ab", 32))
	if err == nil {
		t.Fatalf("missing origin accepted: %s", out)
	}

	// 5. full dry-run: prints the plan, contacts nothing
	out, err = run(cleanEnv, "--dry-run", "--trust-pub", strings.Repeat("ab", 32),
		"--origin", "https://controller.example.com:8080")
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, out)
	}
	for _, want := range []string{"TRUST_PUB", "SWARM_ORIGIN", "admin/guests", "dry-run: no Cloudflare resources"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dry-run plan missing %q:\n%s", want, out)
		}
	}

	// 6. without --dry-run and without credentials: refused BEFORE any tool
	out, err = run(cleanEnv, "--trust-pub", strings.Repeat("ab", 32),
		"--origin", "https://controller.example.com:8080")
	if err == nil {
		t.Fatalf("provisioning without Cloudflare credentials succeeded: %s", out)
	}
	if !strings.Contains(out, "no Cloudflare API token") {
		t.Fatalf("refusal reason not the missing credentials: %s", out)
	}
}

