package main

// wireguard.go — V61 native WireGuard overlay wiring (master prompt
// "NATIVE WIREGUARD SUBSYSTEM INTEGRATION", 2026-12-31).
//
// This file is the ONLY place the daemon touches the overlay: it starts
// the subsystem, feeds it controller-SIGNED member records, and exposes
// its status. Every automatic behavior (keys, tunnel IPs, peers, NAT
// traversal, relay fallback) lives in internal/wgtunnel.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/configfile"
	"github.com/smahud/SpeedtestServerSwarm/internal/native"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/wgtunnel"
)

// wgEnabled reports whether the overlay runs on this daemon (default ON —
// the operator mandate: every node automatically has the overlay; the
// single loud opt-out exists for measurement-isolated labs: the scale lab
// measures the pre-V61 control-plane convergence/CPU budget, and the
// overlay has its own dedicated convergence tests).
func wgEnabled() bool {
	return strings.TrimSpace(os.Getenv("STS_WIREGUARD")) != "0"
}

// wgPort returns the overlay UDP port — the product's single mandatory
// port (V55 lock; 8080).
func wgPort() int { return configfile.MandatoryPort }

// wgRelayEnabled reports whether this member accepts relay frames for
// other members (default ON — mandate Part 8: every eligible member can
// be a coordination bridge; the controller is NOT privileged).
func wgRelayEnabled() bool {
	return strings.TrimSpace(os.Getenv("STS_WG_RELAY")) != "0"
}

// wgNativeDemux returns the overlay's shared-socket demultiplexer for the
// native plane (nil when the overlay is off — the native hot path then
// keeps its exact pre-V61 shape: one nil-check per datagram).
func wgNativeDemux() native.WGPacketDemux {
	if wgSubGlobal == nil {
		return nil
	}
	return wgSubGlobal.Demux()
}

// wgSubGlobal mirrors the daemon's overlay pointer for the native wiring
// (assigned in main() before the native server is built).
var wgSubGlobal *wgtunnel.Subsystem

// startWireguardSubsystem builds and starts the overlay for this daemon.
// handler may be nil (deferred SetHandler wiring — the roles build their
// control muxes at different points).
func startWireguardSubsystem(stateDir, nodeID, role string, handler http.Handler) *wgtunnel.Subsystem {
	sub, err := wgtunnel.New(wgtunnel.Config{
		StateDir: stateDir,
		NodeID:   nodeID,
		WGPort:   wgPort(),
		Handler:  handler,
		// V62 Part 8: EVERY member is relay-capable by default (the V61
		// controller-only relay is gone); a member opts out explicitly for
		// constrained hosts (STS_WG_RELAY=0 — e.g. a lab node that must not
		// carry coordination for others).
		RelayCapable: role != "" && wgRelayEnabled(),
		Controller:   role == "controller", // tunnel-IP allocation + relay observation
		Events: func(kind string, fields map[string]any) {
			// bounded operator visibility on the daemon journal (never a
			// secret: private keys exist only inside the key manager)
			b, _ := json.Marshal(fields)
			log.Printf("wireguard: %s %s", kind, b)
		},
	})
	if err != nil {
		// Fail-visible but NON-FATAL (V61 §11): a node whose overlay cannot
		// initialize keeps serving measurement + public-path coordination;
		// its status honestly reports the overlay as absent.
		log.Printf("wireguard: DISABLED (initialization failed — coordination falls back to the public path): %v", err)
		return nil
	}
	if err := sub.Start(context.Background()); err != nil {
		log.Printf("wireguard: DISABLED (start failed — coordination falls back to the public path): %v", err)
		sub.Close()
		return nil
	}
	log.Printf("wireguard: overlay started (pub=%s port=%d relay=%v)", sub.SelfPubB64(), wgPort(), role == "controller")
	return sub
}

// wgSpecsFromMembers converts controller-SIGNED member records into the
// overlay's authorized peer set. THE AUTHORIZATION RULE (V61 §10): a peer
// exists only when the controller signed BOTH wg_pub AND wg_ip into the
// snapshot this registry absorbed — never from an address, a public key
// alone, or an unverified source.
func wgSpecsFromMembers(members []swarm.Member, selfID swarm.NodeID) (specs []wgtunnel.PeerSpec, selfIP net.IP) {
	for _, m := range members {
		if m.Health == "revoked" {
			continue // revoked members are removed everywhere, fail closed
		}
		if string(m.ID) == string(selfID) {
			if m.WgIP != "" {
				selfIP = net.ParseIP(m.WgIP)
			}
			continue
		}
		if m.WgPub == "" || m.WgIP == "" {
			continue // not overlay-authorized (old binary or controller not yet V61)
		}
		pub, err := wgtunnel.ParsePubBase64(m.WgPub)
		if err != nil {
			continue // malformed signed key: skip honestly, never half-configure
		}
		ip := net.ParseIP(m.WgIP)
		if ip == nil || ip.To4() == nil {
			continue
		}
		spec := wgtunnel.PeerSpec{
			NodeID:        string(m.ID),
			Pub:           pub,
			TunnelIP:      ip.To4(),
			RelayCap:      m.WgRelay,
			HTTPPEndpoint: m.Endpoint,
		}
		if rk, err := base64.StdEncoding.DecodeString(m.WgRelayKey); err == nil && len(rk) == 32 {
			copy(spec.RelayKey[:], rk)
		}
		// V65 WGR3 (Workstream C): the member's relay-SIGN public key (nil =
		// pre-V65 binary or heartbeat not yet carried; WGR2 applies toward it).
		if m.WgRelaySignPub != "" {
			if sp, err := wgtunnel.ParseRelaySignPubBase64(m.WgRelaySignPub); err == nil {
				spec.RelaySignPub = sp
			}
		}
		seen := map[string]bool{}
		addCandidate := func(c string) {
			if c == "" || seen[c] || len(seen) >= 4 {
				return
			}
			seen[c] = true
			spec.Candidates = append(spec.Candidates, c)
		}
		// Direct endpoint candidates, best first: the controller-relay-
		// observed live address, then the STUN self-observation, then the
		// member's advertised https endpoint host on the overlay UDP port.
		if m.WgEndpoint != "" {
			addCandidate(m.WgEndpoint)
		}
		if host := wgUDPHostPort(m.Endpoint); host != "" {
			addCandidate(host)
		}
		specs = append(specs, spec)
	}
	return specs, selfIP
}

// wgSelfRelayKey extracts THIS node's relay key from its own signed member
// record (empty [32]byte when the controller has not issued one yet).
func wgSelfRelayKey(members []swarm.Member, selfID swarm.NodeID) [32]byte {
	for _, m := range members {
		if string(m.ID) == string(selfID) {
			if rk, err := base64.StdEncoding.DecodeString(m.WgRelayKey); err == nil && len(rk) == 32 {
				var out [32]byte
				copy(out[:], rk)
				return out
			}
			return [32]byte{}
		}
	}
	return [32]byte{}
}

// wgUDPHostPort derives the overlay UDP endpoint candidate from a member's
// advertised https endpoint (same host, port 8080 — the single-port
// product contract; the default when nothing better is observed).
func wgUDPHostPort(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return ""
	}
	host := u.Hostname()
	if host == "" {
		return ""
	}
	port := u.Port()
	if port == "" {
		port = "8080"
	}
	return net.JoinHostPort(host, port)
}

// wgReconcileNode is the node-side apply: every successfully applied
// controller-signed snapshot converges the overlay's authorized peer set.
func wgReconcileNode(sub *wgtunnel.Subsystem, reg *swarm.Registry, selfID swarm.NodeID) {
	if sub == nil || reg == nil {
		return
	}
	members := reg.All()
	specs, selfIP := wgSpecsFromMembers(members, selfID)
	if selfIP != nil {
		sub.SetSelfIP(selfIP)
	}
	sub.Reconcile(specs, wgSelfRelayKey(members, selfID))
}

// wgReconcileController is the controller-side apply: the controller holds
// its own member registry (no agent); a bounded ticker converges the
// overlay from the same records it signs for everyone else.
func wgReconcileController(ctx context.Context, sub *wgtunnel.Subsystem, ctrlMembers func() []swarm.Member, selfID swarm.NodeID) {
	if sub == nil || ctrlMembers == nil {
		return
	}
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				members := ctrlMembers()
				specs, selfIP := wgSpecsFromMembers(members, selfID)
				if selfIP != nil {
					sub.SetSelfIP(selfIP)
				}
				sub.Reconcile(specs, wgSelfRelayKey(members, selfID))
			}
		}
	}()
}

// wgStatusRoute installs the overlay observability route on the daemon's
// control surface (node mux: public like /health — the data it exposes
// already travels in controller-signed snapshots; controller mux: behind
// the operator bearer auth like every admin route).
func wgStatusRoute(mux *http.ServeMux, sub *wgtunnel.Subsystem, auth func(*http.Request) bool) {
	mux.HandleFunc("GET /swarm/v1/wireguard", func(w http.ResponseWriter, r *http.Request) {
		if auth != nil && !auth(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if sub == nil {
			jsonWgResp(w, map[string]any{"enabled": false})
			return
		}
		jsonWgResp(w, sub.Status())
	})
}

func jsonWgResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}
