// Package configfile loads OoklaServer.properties — the ONLY port source for
// this project (binding operator decision, mirroring the old repository
// rule): tcpPorts/udpPorts/httpPorts comma lists. Since 2026-12-29 (V55-03)
// the missing-file default is 8080-only (previously "5060,8080", the
// official-binary default). Port 8080 is MANDATORY for every service need
// of the project; validation fails closed without it.
package configfile

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Properties is the parsed OoklaServer.properties subset the Swarm uses.
type Properties struct {
	TCPPorts  []int
	UDPPorts  []int
	HTTPPorts []int
	// raw key/value pairs (preserved for future parity keys)
	Raw map[string]string
}

// MandatoryPort is required on TCP, UDP and HTTP port lists.
const MandatoryPort = 8080

// DefaultPorts is the MISSING-FILE fallback. Dated deviation 2026-12-29
// (V55-03 single-port architecture lock): the official OoklaServer binary
// defaults to "5060,8080", but the Swarm product is 8080-ONLY by binding
// operator decision (V18 Part 9; V55 Part 7.1 "do not silently maintain
// port 5060 as a project fallback"). Port 5060 remains available ONLY by
// explicit operator configuration in OoklaServer.properties — the external
// registered-host compliance case (Ookla hosting docs require 8080 AND
// 5060 on public speedtest.net hosts) — never as a silent default.
var DefaultPorts = []int{8080}

// Load reads path and validates. Rules (fail-closed):
//  1. missing file -> defaults (5060,8080);
//  2. empty tcpPorts/udpPorts key -> defaults;
//  3. 8080 must be present in tcpPorts, udpPorts AND httpPorts;
//  4. all values must be valid ports (1..65535), duplicates collapsed;
//  5. duplicate ACTIVE keys are ambiguous and REJECTED with both line
//     numbers (V20 5.4: the official POCO parser silently keeps the last
//     value — an operator-approved deviation; ambiguity is never accepted).
func Load(path string) (*Properties, error) {
	p := &Properties{Raw: map[string]string{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// missing file: defaults (still validated below)
			p.TCPPorts = append([]int(nil), DefaultPorts...)
			p.UDPPorts = append([]int(nil), DefaultPorts...)
			p.HTTPPorts = append([]int(nil), DefaultPorts...)
			if verr := p.validate(); verr != nil {
				return nil, verr
			}
			return p, nil
		}
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	seenLine := map[string]int{} // first active occurrence per key
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue // not a key=value assignment (commented/list residue)
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if first, dup := seenLine[k]; dup {
			return nil, fmt.Errorf("%s: duplicate active key %q (lines %d and %d) — ambiguous configuration is rejected (set the key exactly once)",
				path, k, first, i+1)
		}
		seenLine[k] = i + 1
		p.Raw[k] = v
	}
	var perr error
	if p.TCPPorts, perr = portList(p.Raw["OoklaServer.tcpPorts"]); perr != nil {
		return nil, fmt.Errorf("OoklaServer.tcpPorts: %w", perr)
	}
	if p.UDPPorts, perr = portList(p.Raw["OoklaServer.udpPorts"]); perr != nil {
		return nil, fmt.Errorf("OoklaServer.udpPorts: %w", perr)
	}
	if p.HTTPPorts, perr = portList(p.Raw["OoklaServer.httpPorts"]); perr != nil {
		return nil, fmt.Errorf("OoklaServer.httpPorts: %w", perr)
	}
	// empty lists fall back to the official default
	if len(p.TCPPorts) == 0 {
		p.TCPPorts = append([]int(nil), DefaultPorts...)
	}
	if len(p.UDPPorts) == 0 {
		p.UDPPorts = append([]int(nil), DefaultPorts...)
	}
	if len(p.HTTPPorts) == 0 {
		p.HTTPPorts = []int{MandatoryPort}
	}
	if err := p.validate(); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Properties) validate() error {
	for name, list := range map[string][]int{
		"OoklaServer.tcpPorts":  p.TCPPorts,
		"OoklaServer.udpPorts":  p.UDPPorts,
		"OoklaServer.httpPorts": p.HTTPPorts,
	} {
		has8080 := false
		for _, v := range list {
			if v == MandatoryPort {
				has8080 = true
			}
		}
		if !has8080 {
			return fmt.Errorf("%s: port 8080 is mandatory (got %v)", name, list)
		}
	}
	return nil
}

func portList(s string) ([]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var out []int
	seen := map[int]bool{}
	for _, tok := range strings.Split(s, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		n, err := strconv.Atoi(tok)
		if err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("invalid port %q", tok)
		}
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out, nil
}
