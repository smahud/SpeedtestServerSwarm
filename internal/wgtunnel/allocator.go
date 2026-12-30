package wgtunnel

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"

	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
)

// allocator is the CONTROLLER-side tunnel IP allocator (V61 §9): every
// member gets a unique /32 from the swarm's virtual coordination subnet.
// Assignments are durable (wg_alloc.json in the controller state dir,
// atomic write) and STABLE — a rejoining node gets its previous address
// back whenever it is still free, so tunnel IPs behave like node identity,
// not like DHCP leases.
//
// The subnet is purely VIRTUAL: tunnel IPs never touch the host routing
// table or any interface (the whole overlay is in-process), so the default
// choice can never collide with real VPS networking in any operational
// sense. 100.100.0.0/16 is the documented default; the controller pins it
// in wg_alloc.json on first run so a fleet never silently changes ranges.
const (
	allocFile        = "wg_alloc.json"
	defaultAllocCIDR = "100.100.0.0/16"
	allocMaxMembers  = 65534
)

type allocFileForm struct {
	Subnet   string            `json:"subnet"`
	Assigned map[string]string `json:"assigned"` // nodeID -> tunnel IP
}

type allocator struct {
	mu       sync.Mutex
	path     string
	subnet   *net.IPNet
	nextHost uint32
	assigned map[string]string
	used     map[string]bool
}

// newAllocator restores (or initializes) the durable allocation state in
// stateDir. Fails closed on a corrupt file or a subnet change mid-fleet —
// the operator resolves it deliberately; the allocator never guesses.
func newAllocator(stateDir string) (*allocator, error) {
	path := filepath.Join(stateDir, allocFile)
	_, ipnet, err := net.ParseCIDR(defaultAllocCIDR)
	if err != nil {
		return nil, err
	}
	a := &allocator{
		path:     path,
		subnet:   ipnet,
		nextHost: 1, // host 0 is the subnet base — never assigned
		assigned: map[string]string{},
		used:     map[string]bool{},
	}
	if b, err := os.ReadFile(path); err == nil {
		var f allocFileForm
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, fmt.Errorf("wgtunnel: corrupt %s: %w", path, err)
		}
		_, ipnet, err := net.ParseCIDR(f.Subnet)
		if err != nil || f.Subnet != defaultAllocCIDR {
			return nil, fmt.Errorf("wgtunnel: %s carries subnet %q — refusing to reallocate a live fleet to a different range", path, f.Subnet)
		}
		a.subnet = ipnet
		var maxHost uint32
		for id, ip := range f.Assigned {
			pip := net.ParseIP(ip)
			if id == "" || pip == nil || !a.subnet.Contains(pip) {
				return nil, fmt.Errorf("wgtunnel: %s has a corrupt entry (%q -> %q)", path, id, ip)
			}
			a.assigned[id] = ip
			a.used[ip] = true
			if h := hostOf(pip, ipnet); h > maxHost {
				maxHost = h
			}
		}
		a.nextHost = maxHost + 1
		if a.nextHost < 1 {
			a.nextHost = 1
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("wgtunnel: read %s: %w", path, err)
	}
	if err := a.persistLocked(); err != nil {
		return nil, err
	}
	return a, nil
}

// Allocate returns the member's tunnel IP, reusing the previous assignment
// when it is still held by the same member, else claiming the next free
// address. Durable before return (the controller signs the assignment into
// the next snapshot only after it is on disk).
func (a *allocator) Allocate(nodeID string) (string, error) {
	if nodeID == "" {
		return "", fmt.Errorf("wgtunnel: allocate: empty node id")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if ip, ok := a.assigned[nodeID]; ok {
		return ip, nil
	}
	if len(a.assigned) >= allocMaxMembers {
		return "", fmt.Errorf("wgtunnel: allocation subnet exhausted")
	}
	base := a.subnet.IP.To4()
	for a.nextHost < allocMaxMembers {
		host := a.nextHost
		a.nextHost++
		ip := make(net.IP, 4)
		copy(ip, base)
		binary.BigEndian.PutUint32(ip, binary.BigEndian.Uint32(ip)+host)
		str := ip.String()
		if !a.used[str] {
			a.assigned[nodeID] = str
			a.used[str] = true
			if err := a.persistLocked(); err != nil {
				// roll back the in-memory claim: never sign what is not durable
				delete(a.assigned, nodeID)
				delete(a.used, str)
				return "", err
			}
			return str, nil
		}
	}
	return "", fmt.Errorf("wgtunnel: allocation subnet exhausted")
}

// Release frees a member's assignment (leave/revoke). The address returns
// to the pool but is NOT immediately reused for a different member until
// the counter wraps onto it — a leaving node's stale peers simply fail to
// decrypt instead of confusing traffic with a successor's.
func (a *allocator) Release(nodeID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ip, ok := a.assigned[nodeID]
	if !ok {
		return
	}
	delete(a.assigned, nodeID)
	delete(a.used, ip)
	_ = a.persistLocked()
}

// Assigned returns a copy of the current assignments (observability).
func (a *allocator) Assigned() map[string]string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make(map[string]string, len(a.assigned))
	for k, v := range a.assigned {
		out[k] = v
	}
	return out
}

// Subnet returns the coordination subnet string.
func (a *allocator) Subnet() string {
	return a.subnet.String()
}

func (a *allocator) persistLocked() error {
	form := allocFileForm{Subnet: a.subnet.String(), Assigned: a.assigned}
	b, err := json.Marshal(form)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.path), 0o700); err != nil {
		return err
	}
	return durable.WriteFileAtomic(a.path, b, 0o600)
}

func hostOf(ip net.IP, ipnet *net.IPNet) uint32 {
	base := ipnet.IP.To4()
	if base == nil {
		return 0
	}
	return binary.BigEndian.Uint32(ip.To4()) - binary.BigEndian.Uint32(base)
}
