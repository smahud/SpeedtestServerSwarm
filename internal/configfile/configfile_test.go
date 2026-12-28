package configfile

import (
	"os"
	"path/filepath"
	"testing"
)

func writeProps(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "OoklaServer.properties")
	if err := os.WriteFile(p, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDefaultFileMissing(t *testing.T) {
	p, err := Load(filepath.Join(t.TempDir(), "nonexistent.properties"))
	if err != nil {
		t.Fatal(err)
	}
	// V55-03 (2026-12-29): missing-file default is 8080-only — 5060 is
	// never a silent fallback (explicit configuration only).
	if len(p.TCPPorts) != 1 || p.TCPPorts[0] != 8080 {
		t.Fatalf("tcp = %v", p.TCPPorts)
	}
	if len(p.UDPPorts) != 1 || p.UDPPorts[0] != 8080 {
		t.Fatalf("udp = %v", p.UDPPorts)
	}
	if len(p.HTTPPorts) != 1 || p.HTTPPorts[0] != 8080 {
		t.Fatalf("http = %v", p.HTTPPorts)
	}
}

func TestOfficialTemplate(t *testing.T) {
	f := writeProps(t, "OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\n")
	p, err := Load(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.TCPPorts) != 2 || p.TCPPorts[0] != 5060 {
		t.Fatalf("tcp = %v", p.TCPPorts)
	}
	if len(p.HTTPPorts) != 1 || p.HTTPPorts[0] != 8080 {
		t.Fatalf("http = %v", p.HTTPPorts)
	}
}

func Test8080MandatoryEverywhere(t *testing.T) {
	// 8080 missing from tcpPorts -> error
	f := writeProps(t, "OoklaServer.tcpPorts = 5060\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\n")
	if _, err := Load(f); err == nil {
		t.Fatal("tcp without 8080 accepted")
	}
	// 8080 missing from udpPorts -> error
	f = writeProps(t, "OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5061\nOoklaServer.httpPorts = 8080\n")
	if _, err := Load(f); err == nil {
		t.Fatal("udp without 8080 accepted")
	}
	// httpPorts without 8080 -> error (http lives on 8080)
	f = writeProps(t, "OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 9090\n")
	if _, err := Load(f); err == nil {
		t.Fatal("http without 8080 accepted")
	}
}

func TestEmptyKeyFallsBackToDefault(t *testing.T) {
	f := writeProps(t, "# only comments\nOoklaServer.tcpPorts =\n")
	p, err := Load(f)
	if err != nil {
		t.Fatal(err)
	}
	// V55-03 (2026-12-29): the empty-key fallback is 8080-only.
	if len(p.TCPPorts) != 1 || p.TCPPorts[0] != 8080 {
		t.Fatalf("tcp = %v", p.TCPPorts)
	}
}

func TestInvalidPortRejected(t *testing.T) {
	f := writeProps(t, "OoklaServer.tcpPorts = 8080,banana\n")
	if _, err := Load(f); err == nil {
		t.Fatal("non-numeric port accepted")
	}
	f = writeProps(t, "OoklaServer.tcpPorts = 8080,70000\n")
	if _, err := Load(f); err == nil {
		t.Fatal("out-of-range port accepted")
	}
}

func TestDuplicatesCollapsed(t *testing.T) {
	f := writeProps(t, "OoklaServer.tcpPorts = 8080,8080,5060\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\n")
	p, err := Load(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.TCPPorts) != 2 {
		t.Fatalf("duplicates not collapsed: %v", p.TCPPorts)
	}
}

func TestCommentsAndSpaces(t *testing.T) {
	f := writeProps(t, "# OoklaServer Configuration\n\n  OoklaServer.tcpPorts = 5060, 8080  \nOoklaServer.udpPorts=5060,8080\n")
	p, err := Load(f)
	if err != nil {
		t.Fatal(err)
	}
	if p.Raw["OoklaServer.tcpPorts"] != "5060, 8080" {
		t.Fatalf("raw = %q", p.Raw["OoklaServer.tcpPorts"])
	}
	if len(p.TCPPorts) != 2 {
		t.Fatalf("tcp = %v", p.TCPPorts)
	}
}
