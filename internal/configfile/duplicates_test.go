package configfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTmp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "OoklaServer.properties")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDuplicateActiveKeyRejected (V20 5.4): duplicate ACTIVE keys are
// ambiguous and must fail closed with both line numbers — never silently
// last-win like the official POCO parser (operator-approved deviation).
func TestDuplicateActiveKeyRejected(t *testing.T) {
	p := writeTmp(t, "OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.tcpPorts = 8080\n")
	_, err := Load(p)
	if err == nil {
		t.Fatal("duplicate active key must be rejected")
	}
	if !strings.Contains(err.Error(), "duplicate active key") ||
		!strings.Contains(err.Error(), "\"OoklaServer.tcpPorts\"") ||
		!strings.Contains(err.Error(), "line") {
		t.Fatalf("error must name the key and both lines: %v", err)
	}
}

// TestDuplicateDifferentKeysOK: distinct keys never collide.
func TestDuplicateDifferentKeysOK(t *testing.T) {
	p := writeTmp(t, "OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\n")
	props, err := Load(p)
	if err != nil {
		t.Fatalf("distinct keys must load: %v", err)
	}
	if len(props.TCPPorts) != 2 || props.TCPPorts[0] != 5060 {
		t.Fatalf("tcp ports: %v", props.TCPPorts)
	}
}

// TestDuplicateCommentedKeyOK: a commented copy of an active key is not a
// duplicate (comments are inactive).
func TestDuplicateCommentedKeyOK(t *testing.T) {
	p := writeTmp(t, "# OoklaServer.tcpPorts = 5060,8080\nOoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\n")
	if _, err := Load(p); err != nil {
		t.Fatalf("commented duplicate must load: %v", err)
	}
}

// TestReferenceAndTemplateFilesLoad: both canonical property files in the
// repository must still load under the duplicate rejection rule.
func TestReferenceAndTemplateFilesLoad(t *testing.T) {
	for _, p := range []string{"../../OoklaServer.properties", "../../templates/OoklaServer.properties"} {
		if _, err := Load(p); err != nil {
			t.Errorf("%s must load (no duplicate active keys): %v", p, err)
		}
	}
}
