package main

import (
	"crypto/tls"
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/configfile"
)

// TestMinTLSVersion (V19 Part 5.5): openSSL.server.minimumTLSProtocol is
// applied dynamically. 1.3 and 1.2 are honored; insecure 1.1/1.0 and garbage
// values never lower the floor below TLS 1.2.
func TestMinTLSVersion(t *testing.T) {
	cases := []struct {
		in   string
		want uint16
	}{
		{"", tls.VersionTLS12},
		{"1.2", tls.VersionTLS12},
		{" 1.2 ", tls.VersionTLS12},
		{"1.3", tls.VersionTLS13},
		{"1.1", tls.VersionTLS12}, // insecure: refused, floor stays 1.2
		{"1.0", tls.VersionTLS12}, // insecure: refused, floor stays 1.2
		{"9.9", tls.VersionTLS12}, // unrecognized: default
		{"tls1.2", tls.VersionTLS12},
	}
	for _, c := range cases {
		if got := minTLSVersion(c.in); got != c.want {
			t.Errorf("minTLSVersion(%q) = %04x, want %04x", c.in, got, c.want)
		}
	}
}

// TestPropsIntAnyOfficialHeaderKeyFirst (V19 Part 5.5): the official
// OoklaServer.http.maxHeadersSize key takes precedence over the legacy
// project key OoklaServer.maxHeadersSize; both remain accepted so the
// installer, the deployment template and the runtime agree.
func TestPropsIntAnyOfficialHeaderKeyFirst(t *testing.T) {
	p := &configfile.Properties{Raw: map[string]string{}}
	if got := propsIntAny(p, "OoklaServer.http.maxHeadersSize", "OoklaServer.maxHeadersSize"); got != 0 {
		t.Fatalf("empty: got %d, want 0", got)
	}
	p.Raw["OoklaServer.maxHeadersSize"] = "4096"
	if got := propsIntAny(p, "OoklaServer.http.maxHeadersSize", "OoklaServer.maxHeadersSize"); got != 4096 {
		t.Fatalf("legacy key only: got %d, want 4096", got)
	}
	p.Raw["OoklaServer.http.maxHeadersSize"] = "8192"
	if got := propsIntAny(p, "OoklaServer.http.maxHeadersSize", "OoklaServer.maxHeadersSize"); got != 8192 {
		t.Fatalf("official key must win: got %d, want 8192", got)
	}
	// non-numeric values fall through to the remaining key (no silent 0)
	p.Raw["OoklaServer.http.maxHeadersSize"] = "garbage"
	if got := propsIntAny(p, "OoklaServer.http.maxHeadersSize", "OoklaServer.maxHeadersSize"); got != 4096 {
		t.Fatalf("invalid official value must fall back to legacy: got %d, want 4096", got)
	}
}
