package control

// Controller locator state, force re-announcement and operator status
// (F30/T19, V7b). One durable, monotonic, INDEPENDENT locator revision that
// survives restart, advances on locator-only changes and manual force
// re-announcements (even when the URL is unchanged), and never rides the
// membership registry revision.
//
// Operator surface (controller-only, operator-bearer authenticated — same
// wrap() as /admin/ops):
//
//      GET  /swarm/v1/admin/discovery/status   — locator state + truthful
//                                               per-member ack coverage
//      POST /swarm/v1/admin/discovery/announce — validate → preflight →
//                                               persist → sign → audit →
//                                               push (bounded) → publish to
//                                               approved Guests
//
// The announcement reaches nodes through EVERY existing verified path:
// direct push (this file), heartbeat/sync responses (the signed snapshot
// now carries the locator state), inbound/outbound P2P gossip (NodeMux
// routes envelopes through the Agent's single verified apply), and approved
// Guests (the signed discovery document carries the same state).
//
// No operator token ever appears in a URL, page source, localStorage or
// logs. No node edits its .env to follow a moved controller.

import (
        "bytes"
        "context"
        "crypto/ed25519"
        "encoding/base64"
        "encoding/json"
        "errors"
        "fmt"
        "io"
        "net"
        "net/http"
        "net/url"
        "os"
        "path/filepath"
        "sort"
        "strings"
        "sync"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/swarm"
)

// locatorAnnounceLease bounds how long consumers treat an announcement as
// fresh when they cannot re-verify (bounded staleness lease; 0 = no expiry
// is also supported by the wire format, but the announce API always sets a
// finite lease).
const locatorAnnounceLease = 7 * 24 * time.Hour

// maxAnnounceFallbacks bounds the fallback locator list (CONTRACT §0.2.1).
const maxAnnounceFallbacks = 4

// LocatorState is the DURABLE controller locator announcement state
// (stateDir/locator.json). Revision is independent of the membership
// registry revision: it advances ONLY through SetMasterAPI/announce and is
// never bumped by membership changes.
type LocatorState struct {
        Revision   int64    `json:"revision"` // independent monotonic locator revision (>=1 once initialized)
        MasterAPI  string   `json:"master_api"`
        Fallbacks  []string `json:"fallbacks,omitempty"`
        Guests     []string `json:"guests,omitempty"` // approved Guest Discovery URLs (F31/T20)
        IssuedAt   int64    `json:"issued_at"`
        ExpiresAt  int64    `json:"expires_at,omitempty"` // announcement lease end (unix seconds)
        PrevMaster string   `json:"prev_master,omitempty"`
        // Source records how the current locator was last set: "env" (startup
        // setter / legacy migration path) or "announce" (operator action with
        // preflight, audit, push). An ANNOUNCED locator cannot be rolled back by
        // a stale environment seed on restart — only a new operator action moves
        // it (fail-visible authority boundary).
        Source string `json:"source"`
}

// locatorPath returns the durable locator state file location.
func (a *APIServer) locatorPath() string {
        return filepath.Join(a.stateDir, "locator.json")
}

// loadLocator restores the durable locator state (NewAPIServerState path).
// A corrupt file is a hard error (fail closed — the controller refuses to
// start with unknown announced-locator state rather than silently
// resetting it, same rule as members.json).
func (a *APIServer) loadLocator() error {
        if a.stateDir == "" {
                return nil
        }
        b, err := os.ReadFile(a.locatorPath())
        if err != nil {
                if os.IsNotExist(err) {
                        return nil
                }
                return fmt.Errorf("control: locator.json: %w", err)
        }
        var st LocatorState
        if err := json.Unmarshal(b, &st); err != nil {
                return fmt.Errorf("control: corrupt locator.json: %w", err)
        }
        if st.Revision > 0 && st.MasterAPI != "" {
                a.loc = st
                a.masterAPI = st.MasterAPI
        }
        return nil
}

// persistLocatorLocked writes the locator state atomically (tmp+rename,
// 0600). Must be called with a.mu held. Returns an error so callers can
// implement the persist-before-publish rule fail-visibly.
func (a *APIServer) persistLocatorLocked() error {
        if a.stateDir == "" {
                return nil // memory-only (tests): announce still works in-memory
        }
        b, err := json.Marshal(a.loc)
        if err != nil {
                return err
        }
        tmp := a.locatorPath() + ".tmp"
        if err := os.WriteFile(tmp, b, 0o600); err != nil {
                return fmt.Errorf("write %s: %w", tmp, err)
        }
        if err := os.Rename(tmp, a.locatorPath()); err != nil {
                return fmt.Errorf("rename locator.json: %w", err)
        }
        return nil
}

// SetMasterAPI records the controller's advertised control endpoint; it
// travels inside every signed snapshot so peers learn the controller
// location with the same signature that protects membership (T04/T05).
//
// V7b (F30/T19) semantics:
//   - The FIRST call initializes the durable locator state (revision 1).
//   - A subsequent call with a DIFFERENT URL while the current locator was
//     set through the ENV/startup path is a locator-only change: it
//     advances the revision (legacy migration path, preserved) but does
//     NOT run the operator preflight/push — the audit trail records it as
//     "locator_env_change".
//   - A call with a different URL while the current locator was set
//     through the OPERATOR ANNOUNCE action is IGNORED (durable announced
//     state wins over a stale env seed on restart; only a new operator
//     action may move it).
func (a *APIServer) SetMasterAPI(u string) {
        a.mu.Lock()
        defer a.mu.Unlock()
        switch {
        case a.loc.Revision == 0 || a.loc.MasterAPI == "":
                // first initialization
                a.loc = LocatorState{
                        Revision:  1,
                        MasterAPI: u,
                        Guests:    append([]string(nil), a.guests...),
                        IssuedAt:  time.Now().Unix(),
                        ExpiresAt: time.Now().Add(locatorAnnounceLease).Unix(),
                        Source:    "env",
                }
                a.masterAPI = u
        case a.loc.Source == "announce" && u != a.loc.MasterAPI:
                // announced locator wins: a stale env seed cannot roll it back
                a.masterAPI = a.loc.MasterAPI
        default:
                if u == a.loc.MasterAPI {
                        a.masterAPI = u
                        return
                }
                prev := a.loc.MasterAPI
                a.loc = LocatorState{
                        Revision:   a.loc.Revision + 1,
                        MasterAPI:  u,
                        Fallbacks:  nil, // env changes do not carry fallbacks
                        Guests:     a.loc.Guests,
                        IssuedAt:   time.Now().Unix(),
                        ExpiresAt:  time.Now().Add(locatorAnnounceLease).Unix(),
                        PrevMaster: prev,
                        Source:     "env",
                }
                a.masterAPI = u
        }
        if err := a.persistLocatorLocked(); err != nil {
                // persist-before-publish rule: the in-memory change stands but the
                // announce API (the operator path) refuses to proceed when the
                // durable write fails; here the env path logs it via the audit file.
                a.appendAuditLocked("locator_env_change", "", "persist-failed", a.loc.Revision)
                return
        }
        a.appendAuditLocked("locator_env_change", "", "", a.loc.Revision)
}

// SetGuestLocators records the approved Guest Discovery URLs (F17/F31):
// they travel inside BOTH the signed discovery document and the signed
// snapshot, and are persisted durably as part of the locator state.
// V7b: durable (locator.json); an announced locator's guest list is also
// authoritative over the env seed.
func (a *APIServer) SetGuestLocators(urls []string) {
        a.mu.Lock()
        defer a.mu.Unlock()
        a.guests = boundedURLs(urls, 8)
        a.loc.Guests = append([]string(nil), a.guests...)
        if err := a.persistLocatorLocked(); err != nil {
                return // best-effort for the env path; announce persists fail-visibly
        }
}

// AnnounceRequest is the operator action body (F30/T19 §4.2).
type AnnounceRequest struct {
        MasterAPI string   `json:"master_api"`          // required; may equal the current URL (force re-announce)
        Fallbacks []string `json:"fallbacks,omitempty"` // bounded (<=4), same signer
        // SkipPreflight is RECORDED but ignored in production policy: the
        // preflight (DNS/public address/TLS/same-signer discovery check) is
        // mandatory. It exists on the wire so a rejected request can echo why.
        SkipPreflight bool `json:"skip_preflight,omitempty"`
}

// AnnounceResult reports the outcome truthfully: what was pushed, what was
// not, and the resulting revision. Never claims members applied the update
// when only a subset acknowledged it.
type AnnounceResult struct {
        OK            bool   `json:"ok"`
        Reason        string `json:"reason,omitempty"`
        LocatorRev    int64  `json:"locator_rev"`
        MasterAPI     string `json:"master_api"`
        Fallbacks     []string `json:"fallbacks,omitempty"`
        IssuedAt      int64  `json:"issued_at"`
        ExpiresAt     int64  `json:"expires_at,omitempty"`
        KnownMembers  int    `json:"known_members"`
        Pushed        int    `json:"pushed"`           // nodes that answered the direct push OK
        PushFailed    int    `json:"push_failed"`      // known members the push could not reach
        Guests        int    `json:"guests"`           // approved guest URLs
        GuestsPushed  int    `json:"guests_pushed"`    // guests that accepted the publication
        GuestsFailed  int    `json:"guests_failed"`
        AckedNow      int    `json:"acked_now"`        // members whose LAST heartbeat already acked >= this revision (usually 0 at announce time)
        OfflineStale  int    `json:"offline_stale"`    // members currently suspect/offline
        Preflight     string `json:"preflight"`        // "ok: verified same NetworkID+signer at <url>"
}

// DiscoveryStatus is the operator status document (GET /admin/discovery/status).
type DiscoveryStatus struct {
        NetworkID     string            `json:"network_id"`
        LocatorRev    int64             `json:"locator_rev"`
        MasterAPI     string            `json:"master_api"`
        Fallbacks     []string          `json:"fallbacks,omitempty"`
        Guests        []string          `json:"guest_locators,omitempty"`
        IssuedAt      int64             `json:"issued_at"`
        ExpiresAt     int64             `json:"expires_at,omitempty"`
        Source        string            `json:"source"`
        PrevMaster    string            `json:"prev_master,omitempty"`
        KnownMembers  int               `json:"known_members"`
        Acked         int               `json:"acked"`        // members that acked the CURRENT revision
        Pending       int               `json:"pending"`      // online-ish members below the current revision
        OfflineStale  int               `json:"offline_stale"`
        ControllerHealth string         `json:"controller_health"` // serving|degraded (signer present, serving)
        Members       []MemberAckState `json:"members"`
}

// MemberAckState is the per-member truthful locator-ack coverage row.
type MemberAckState struct {
        NodeID        string `json:"node_id"`
        Role          string `json:"role"`
        Health        string `json:"health"`
        LastSeenUnix  int64  `json:"last_seen_unix"`
        AckedLocator  int64  `json:"acked_locator_rev"`
        AckedCurrent  bool   `json:"acked_current"`
}

// handleAdminDiscoveryStatus serves GET /swarm/v1/admin/discovery/status
// (operator bearer auth via wrap). Truthful per-member coverage: a member
// counts as acked ONLY when its last signed heartbeat carried LocatorRev >=
// the current announcement revision.
func (a *APIServer) handleAdminDiscoveryStatus(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        jsonResp(w, a.DiscoveryStatus())
}

// GuestsRequest is the operator Guest registration action (F31/T20 §5.2
// step 9-10: submit the provisioned Worker URL for authenticated, auditable
// Controller approval; persist the approved list).
type GuestsRequest struct {
        Approve []string `json:"approve,omitempty"` // guest URLs to add to the approved list
        Revoke  []string `json:"revoke,omitempty"`  // guest URLs to remove from the approved list
}

// GuestsResult reports the approved list and the re-announcement outcome.
type GuestsResult struct {
        OK            bool     `json:"ok"`
        Reason        string   `json:"reason,omitempty"`
        Guests        []string `json:"guest_locators"`
        LocatorRev    int64    `json:"locator_rev"` // the re-announce revision that carries the new list
        Pushed        int      `json:"pushed"`
        PushFailed    int      `json:"push_failed"`
        GuestsPushed  int      `json:"guests_pushed"`
        GuestsFailed  int      `json:"guests_failed"`
}

// handleAdminGuests serves POST /swarm/v1/admin/guests (operator bearer
// auth via wrap): approve/revoke Guest Discovery Worker URLs. Approval
// persists the list durably (locator.json), audits it, and FORCE
// RE-ANNOUNCES the current locator so every node learns the new approved
// guest list through the signed snapshot (no .env edits, F31 §5.1).
// Guest URLs must be public HTTPS (they are served to every node).
func (a *APIServer) handleAdminGuests(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var req GuestsRequest
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        res := a.ApproveGuests(r.Context(), req)
        code := http.StatusOK
        if !res.OK {
                code = http.StatusBadRequest
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(code)
        jsonResp(w, res)
}

// validGuestURL validates an approved Guest locator: public HTTPS only
// (nodes and workers fetch it from anywhere; no userinfo/query/fragment).
func validGuestURL(u string) error {
        if u == "" {
                return errors.New("empty guest URL")
        }
        if len(u) > 512 {
                return errors.New("guest URL too long")
        }
        p, err := url.Parse(u)
        if err != nil {
                return fmt.Errorf("guest URL parse: %w", err)
        }
        if p.Scheme != "https" {
                return fmt.Errorf("guest URL must be https, got %q", p.Scheme)
        }
        if p.Host == "" {
                return errors.New("guest URL missing host")
        }
        if p.User != nil || p.RawQuery != "" || p.Fragment != "" {
                return errors.New("guest URL must not carry userinfo/query/fragment")
        }
        return nil
}

// ApproveGuests updates the approved Guest locator list and re-announces
// (programmatic entry point; also used by tests).
func (a *APIServer) ApproveGuests(ctx context.Context, req GuestsRequest) GuestsResult {
        // validate every candidate URL first (fail closed: nothing changes on refusal)
        for _, g := range append(append([]string(nil), req.Approve...), req.Revoke...) {
                if err := validGuestURL(g); err != nil {
                        return GuestsResult{Reason: fmt.Sprintf("invalid guest URL %q: %v", g, err)}
                }
        }
        if len(req.Approve) > 8 {
                return GuestsResult{Reason: "too many guests (max 8)"}
        }

        a.mu.Lock()
        cur := append([]string(nil), a.loc.Guests...)
        a.mu.Unlock()
        // apply the set difference (bounded, deduplicated, order-stable)
        revoke := map[string]bool{}
        for _, g := range req.Revoke {
                revoke[g] = true
        }
        next := make([]string, 0, len(cur)+len(req.Approve))
        seen := map[string]bool{}
        for _, g := range cur {
                if !revoke[g] && !seen[g] {
                        seen[g] = true
                        next = append(next, g)
                }
        }
        for _, g := range req.Approve {
                if !seen[g] && !revoke[g] {
                        seen[g] = true
                        next = append(next, g)
                }
        }

        a.mu.Lock()
        a.guests = next
        a.loc.Guests = append([]string(nil), next...)
        if err := a.persistLocatorLocked(); err != nil {
                // rollback: nothing is announced or approved on a failed persist
                a.guests = cur
                a.loc.Guests = cur
                a.mu.Unlock()
                return GuestsResult{Reason: "durable persist failed (nothing changed): " + err.Error()}
        }
        a.appendAuditLocked("guests_approved", "", "", a.loc.Revision)
        master := a.loc.MasterAPI
        a.mu.Unlock()

        // force re-announce the CURRENT locator so every node + guest learns the
        // new approved list through signed state (bounded push + publication).
        ann := a.AnnounceLocator(ctx, AnnounceRequest{MasterAPI: master})
        res := GuestsResult{
                OK:           ann.OK,
                Guests:       next,
                LocatorRev:   ann.LocatorRev,
                Pushed:       ann.Pushed,
                PushFailed:   ann.PushFailed,
                GuestsPushed: ann.GuestsPushed,
                GuestsFailed: ann.GuestsFailed,
        }
        if !ann.OK {
                res.Reason = "guest list persisted, but the re-announcement failed: " + ann.Reason
        }
        return res
}

// DiscoveryStatus builds the status document (also usable programmatically
// by tests and the daemon status surface).
func (a *APIServer) DiscoveryStatus() DiscoveryStatus {
        a.mu.Lock()
        defer a.mu.Unlock()
        st := DiscoveryStatus{
                NetworkID:  a.networkID,
                LocatorRev: a.loc.Revision,
                MasterAPI:  a.loc.MasterAPI,
                Fallbacks:  append([]string(nil), a.loc.Fallbacks...),
                Guests:     append([]string(nil), a.loc.Guests...),
                IssuedAt:   a.loc.IssuedAt,
                ExpiresAt:  a.loc.ExpiresAt,
                Source:     a.loc.Source,
                PrevMaster: a.loc.PrevMaster,
                KnownMembers: len(a.members),
                ControllerHealth: "serving",
        }
        if len(a.signer) == 0 {
                st.ControllerHealth = "degraded (no signer)"
        }
        ids := make([]string, 0, len(a.members))
        for id := range a.members {
                ids = append(ids, id)
        }
        sort.Strings(ids)
        for _, id := range ids {
                m := a.members[id]
                ack := a.locAck[id]
                row := MemberAckState{
                        NodeID:       id,
                        Role:         m.Role,
                        Health:       m.Health,
                        LastSeenUnix: m.LastSeen.Unix(),
                        AckedLocator: ack,
                        AckedCurrent: ack >= a.loc.Revision && a.loc.Revision > 0,
                }
                st.Members = append(st.Members, row)
                switch {
                case row.AckedCurrent:
                        st.Acked++
                case m.Health == "offline" || m.Health == "suspect" || m.Health == "revoked":
                        st.OfflineStale++
                default:
                        st.Pending++
                }
        }
        return st
}

// handleAdminDiscoveryAnnounce serves POST /swarm/v1/admin/discovery/announce
// (operator bearer auth via wrap): the Change / Force Re-announce Controller
// Locator action (F30/T19). Validation order: request shape → URL safety →
// bounded fallbacks → live preflight → durable persist (BEFORE publish) →
// audit → bounded direct push → Guest publication. Fail-closed at every
// step: a refused announcement changes NOTHING.
func (a *APIServer) handleAdminDiscoveryAnnounce(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "method", http.StatusMethodNotAllowed)
                return
        }
        var req AnnounceRequest
        if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
                http.Error(w, "bad json", http.StatusBadRequest)
                return
        }
        res := a.AnnounceLocator(r.Context(), req)
        code := http.StatusOK
        if !res.OK {
                code = http.StatusBadRequest
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(code) // BEFORE the body: the refusal status must reach the client
        jsonResp(w, res)
}

// AnnounceLocator performs the operator locator announcement. It is also
// the programmatic entry point used by tests.
func (a *APIServer) AnnounceLocator(ctx context.Context, req AnnounceRequest) AnnounceResult {
        a.mu.Lock()
        signer := a.signer
        networkID := a.networkID
        pol := a.epPolicy
        curRev := a.loc.Revision
        curURL := a.loc.MasterAPI
        a.mu.Unlock()

        res := AnnounceResult{
                LocatorRev:   curRev,
                MasterAPI:    curURL,
                KnownMembers: a.memberCount(),
        }

        // 1. request shape + URL safety
        if req.MasterAPI == "" {
                res.Reason = "master_api is required (use the current URL for a force re-announce)"
                return res
        }
        if err := swarm.SafeLocatorURL(req.MasterAPI); err != nil {
                res.Reason = "unsafe locator: " + err.Error()
                return res
        }
        if len(req.Fallbacks) > maxAnnounceFallbacks {
                res.Reason = fmt.Sprintf("too many fallbacks (max %d)", maxAnnounceFallbacks)
                return res
        }
        for _, f := range req.Fallbacks {
                if err := swarm.SafeLocatorURL(f); err != nil {
                        res.Reason = "unsafe fallback locator: " + err.Error()
                        return res
                }
                if f == req.MasterAPI {
                        res.Reason = "fallback duplicates the primary locator"
                        return res
                }
        }
        if req.SkipPreflight {
                // recorded, but the preflight is mandatory policy — not skippable
                res.Reason = "preflight is mandatory and cannot be skipped"
                return res
        }

        // 2. live preflight: DNS/public-address/TLS/redirect/health + signed
        // discovery with the SAME NetworkID and signer.
        pf, err := a.preflightLocator(ctx, req.MasterAPI, signer, networkID, pol)
        if err != nil {
                res.Reason = "preflight failed: " + err.Error()
                return res
        }
        res.Preflight = pf

        // 3. durable persist BEFORE publish (fail-visible: a locator that
        // cannot be persisted is never announced).
        now := time.Now().Unix()
        a.mu.Lock()
        if a.loc.Revision == 0 || a.loc.MasterAPI == "" {
                a.loc = LocatorState{Revision: 1}
        }
        next := LocatorState{
                Revision:   a.loc.Revision + 1,
                MasterAPI:  req.MasterAPI,
                Fallbacks:  boundedURLs(req.Fallbacks, maxAnnounceFallbacks),
                Guests:     append([]string(nil), a.guests...),
                IssuedAt:   now,
                ExpiresAt:  now + int64(locatorAnnounceLease/time.Second),
                PrevMaster: a.loc.MasterAPI,
                Source:     "announce",
        }
        prevState := a.loc
        a.loc = next
        a.masterAPI = next.MasterAPI
        if err := a.persistLocatorLocked(); err != nil {
                a.loc = prevState // rollback: never announce what is not durable
                a.masterAPI = prevState.MasterAPI
                a.mu.Unlock()
                res.Reason = "durable locator persist failed (nothing announced): " + err.Error()
                return res
        }
        a.appendAuditLocked("locator_announce", "", "", next.Revision)
        guests := append([]string(nil), next.Guests...)
        // 4. sign the fresh snapshot ONCE for the direct push
        snapshot, err := a.signedSnapshotLocked()
        a.mu.Unlock()
        if err != nil {
                // signing failed AFTER persist: the state is durable but not
                // distributed this round — report honestly; heartbeat/sync/gossip
                // still distribute it on their normal cadence.
                res.LocatorRev = next.Revision
                res.MasterAPI = next.MasterAPI
                res.Fallbacks = next.Fallbacks
                res.IssuedAt = next.IssuedAt
                res.Reason = "snapshot signing failed after durable persist (normal distribution continues; no push): " + err.Error()
                return res
        }

        res.OK = true
        res.LocatorRev = next.Revision
        res.MasterAPI = next.MasterAPI
        res.Fallbacks = next.Fallbacks
        res.IssuedAt = next.IssuedAt
        res.ExpiresAt = next.ExpiresAt
        res.Guests = len(guests)

        // 5. bounded direct push to every reachable known node member.
        pushed, failed := a.pushAnnouncement(ctx, snapshot)
        res.Pushed = pushed
        res.PushFailed = failed

        // 6. publish to approved Guests.
        if len(guests) > 0 {
                body, gerr := a.SignedDiscoveryEnvelope()
                if gerr == nil {
                        gok, gfail := a.publishToGuests(ctx, guests, body)
                        res.GuestsPushed = gok
                        res.GuestsFailed = gfail
                } else {
                        res.GuestsFailed = len(guests)
                }
        }
        return res
}

// memberCount returns the current member count (helper).
func (a *APIServer) memberCount() int {
        a.mu.Lock()
        defer a.mu.Unlock()
        return len(a.members)
}

// boundedURLs returns a deduplicated bounded copy.
func boundedURLs(urls []string, max int) []string {
        out := make([]string, 0, len(urls))
        seen := map[string]bool{}
        for _, u := range urls {
                if u == "" || seen[u] || len(out) >= max {
                        continue
                }
                seen[u] = true
                out = append(out, u)
        }
        return out
}

// preflightLocator verifies the candidate locator is a real, safe,
// same-identity controller endpoint (F30/T19 §4.2):
//   - DNS resolves (or is an IP literal);
//   - resolved addresses are PUBLIC under the endpoint policy (loopback
//     allowed only in the loud lab policy);
//   - https endpoints present a valid TLS certificate (default client
//     verification; no skip);
//   - redirects are NOT followed (a redirect is a failure);
//   - GET /swarm/v1/discovery answers 200 with a controller-SIGNED
//     document verified against THIS controller's signer and carrying the
//     SAME NetworkID.
//
// The last rule also naturally handles "announce the current URL": the
// controller verifies its own live surface.
func (a *APIServer) preflightLocator(ctx context.Context, target string, signer ed25519.PrivateKey, networkID string, pol EndpointPolicy) (string, error) {
        if len(signer) == 0 {
                return "", errors.New("controller signer not configured")
        }
        u, err := url.Parse(target)
        if err != nil {
                return "", fmt.Errorf("parse: %w", err)
        }
        host := u.Hostname()
        if host == "" {
                return "", errors.New("empty host")
        }
        // DNS + public-address guard (SSRF/metadata protection)
        ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
        if err != nil || len(ips) == 0 {
                return "", fmt.Errorf("DNS resolution failed for %s", host)
        }
        for _, ip := range ips {
                if !pol.AllowPrivate && !ipIsPublic(ip.IP) {
                        return "", fmt.Errorf("resolved address %s is not public (private/loopback/link-local/metadata ranges rejected)", ip.IP)
                }
        }
        client := &http.Client{Timeout: 10 * time.Second}
        // no redirects: a migration strategy based on redirects is forbidden
        client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
                return http.ErrUseLastResponse
        }
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(target, "/")+"/swarm/v1/discovery", nil)
        if err != nil {
                return "", err
        }
        resp, err := client.Do(req)
        if err != nil {
                return "", fmt.Errorf("discovery fetch: %w", err)
        }
        defer resp.Body.Close()
        body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
        if err != nil {
                return "", fmt.Errorf("discovery read: %w", err)
        }
        if resp.StatusCode != http.StatusOK {
                return "", fmt.Errorf("discovery endpoint answered HTTP %d (want 200, no redirects)", resp.StatusCode)
        }
        var doc struct {
                Payload   json.RawMessage `json:"payload"`
                Signature string          `json:"signature"`
        }
        if err := json.Unmarshal(body, &doc); err != nil {
                return "", fmt.Errorf("discovery parse: %w", err)
        }
        sig, err := base64.StdEncoding.DecodeString(doc.Signature)
        if err != nil || len(sig) != ed25519.SignatureSize {
                return "", errors.New("discovery signature encoding invalid")
        }
        pub := signer.Public().(ed25519.PublicKey)
        if !ed25519.Verify(pub, doc.Payload, sig) {
                return "", errors.New("discovery document NOT signed by this controller's signer (different authority — refused)")
        }
        var d struct {
                NetworkID string `json:"network_id"`
                MasterAPI string `json:"master_api"`
        }
        if err := json.Unmarshal(doc.Payload, &d); err != nil {
                return "", fmt.Errorf("discovery payload parse: %w", err)
        }
        if networkID != "" && d.NetworkID != networkID {
                return "", fmt.Errorf("discovery NetworkID %q != this network %q (foreign swarm refused)", d.NetworkID, networkID)
        }
        return fmt.Sprintf("ok: verified same NetworkID %s and signer at %s", networkID, target), nil
}

// pushAnnouncement delivers the fresh signed snapshot to every known node
// member's gossip endpoint with BOUNDED concurrency (8) and a 10s per-node
// timeout. Controller-only members have no node surface and are counted as
// unreachable (fail-visible, not fabricated). Best-effort: nodes that miss
// the push converge through heartbeat/sync/gossip.
func (a *APIServer) pushAnnouncement(ctx context.Context, snapshot json.RawMessage) (pushed, failed int) {
        a.mu.Lock()
        type target struct {
                id   string
                ep   string
                role string
        }
        targets := make([]target, 0, len(a.members))
        for id, m := range a.members {
                if m.Health == "revoked" {
                        continue
                }
                targets = append(targets, target{id: id, ep: m.Endpoint, role: m.Role})
        }
        a.mu.Unlock()

        gossip := &swarm.GossipState{
                From:     "controller",
                SeenAt:   time.Now().Unix(),
                Snapshot: rawToSigned(snapshot),
        }
        body, err := json.Marshal(gossip)
        if err != nil {
                return 0, len(targets)
        }
        client := &http.Client{Timeout: 10 * time.Second}
        sem := make(chan struct{}, 8)
        var wg sync.WaitGroup
        var mu sync.Mutex
        for _, t := range targets {
                if t.ep == "" {
                        mu.Lock()
                        failed++
                        mu.Unlock()
                        continue
                }
                wg.Add(1)
                go func(t target) {
                        defer wg.Done()
                        select {
                        case sem <- struct{}{}:
                                defer func() { <-sem }()
                        case <-ctx.Done():
                                mu.Lock()
                                failed++
                                mu.Unlock()
                                return
                        }
                        req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(t.ep, "/")+"/swarm/v1/gossip", bytes.NewReader(body))
                        if err != nil {
                                mu.Lock()
                                failed++
                                mu.Unlock()
                                return
                        }
                        req.Header.Set("Content-Type", "application/json")
                        resp, err := client.Do(req)
                        if err != nil {
                                mu.Lock()
                                failed++
                                mu.Unlock()
                                return
                        }
                        io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
                        resp.Body.Close()
                        mu.Lock()
                        if resp.StatusCode/100 == 2 {
                                pushed++
                        } else {
                                failed++
                        }
                        mu.Unlock()
                }(t)
        }
        wg.Wait()
        return pushed, failed
}

// publishToGuests pushes the signed discovery envelope to each approved
// guest /publish endpoint (bounded, best-effort, one round).
func (a *APIServer) publishToGuests(ctx context.Context, guests []string, body []byte) (ok, failed int) {
        client := &http.Client{Timeout: 10 * time.Second}
        sem := make(chan struct{}, 8)
        var wg sync.WaitGroup
        var mu sync.Mutex
        for _, g := range guests {
                if g == "" {
                        continue
                }
                wg.Add(1)
                go func(g string) {
                        defer wg.Done()
                        select {
                        case sem <- struct{}{}:
                                defer func() { <-sem }()
                        case <-ctx.Done():
                                mu.Lock()
                                failed++
                                mu.Unlock()
                                return
                        }
                        req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(g, "/")+"/publish", bytes.NewReader(body))
                        if err != nil {
                                mu.Lock()
                                failed++
                                mu.Unlock()
                                return
                        }
                        req.Header.Set("Content-Type", "application/json")
                        resp, err := client.Do(req)
                        if err != nil {
                                mu.Lock()
                                failed++
                                mu.Unlock()
                                return
                        }
                        io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
                        resp.Body.Close()
                        mu.Lock()
                        if resp.StatusCode/100 == 2 {
                                ok++
                        } else {
                                failed++
                        }
                        mu.Unlock()
                }(g)
        }
        wg.Wait()
        return ok, failed
}

// rawToSigned re-parses a marshaled Signed envelope (helper for the push).
func rawToSigned(raw json.RawMessage) *swarm.Signed {
        if len(raw) == 0 {
                return nil
        }
        var s swarm.Signed
        if err := json.Unmarshal(raw, &s); err != nil {
                return nil
        }
        return &s
}
