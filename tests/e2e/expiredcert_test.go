package e2e

// U-03 regression (V24, 2026-12-15): official expired-certificate policy.
//
// Differentially proven against the pinned reference OoklaServer 2.11.5.2
// (sha256 f19e5ed2…, run in an isolated lab with an EXPIRED but
// well-formed RSA-2048/SAN pair — evidence:
// report/evidence/v24-u03-expired-cert-lab/):
//
//   - the official daemon LOADS the expired pair, logs NO expiry
//     diagnostic, does NOT fall back to the self-signed certificate and
//     keeps serving EXACTLY the expired chain on the wire
//     (fingerprint-identical; client-side verification rejects it —
//     that is the client's policy, never the server's);
//   - plaintext NetGauge stays multiplexed on the same port.
//
// The Go daemon is wire-identical on that lane. This test locks the
// policy in: TLS stays up with EXACTLY the configured expired pair
// (never the CN=localhost fallback) and the loud V20 5.3 expiry
// diagnostic is present in the startup log (log-only, additive — not a
// wire divergence).
import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// genExpiredLabCert creates a well-formed self-signed pair whose leaf
// EXPIRED ~24h ago (notBefore 1 year back) — the U-03 lab shape.
func genExpiredLabCert(t *testing.T, dir, cn string) (certPath, keyPath string, leafDER []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial := big.NewInt(time.Now().UnixNano())
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: cn},
		DNSNames:     []string{cn},
		NotBefore:    time.Now().Add(-365 * 24 * time.Hour),
		NotAfter:     time.Now().Add(-24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPath = filepath.Join(dir, cn+"-expired.pem")
	keyPath = filepath.Join(dir, cn+"-expired.key")
	os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0644)
	keyDER, _ := x509.MarshalECPrivateKey(key)
	os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0600)
	return certPath, keyPath, der
}

// TestSSLExpiredPairKeepsServing locks the official U-03 policy: an
// expired-but-well-formed configured pair keeps serving (no refusal, no
// self-signed fallback), with the loud expiry diagnostic logged.
func TestSSLExpiredPairKeepsServing(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	dir := t.TempDir()
	certPath, keyPath, leafDER := genExpiredLabCert(t, dir, "lab-u03-expired")

	propsContent := baseProps +
		"openSSL.server.certificateFile = " + certPath + "\n" +
		"openSSL.server.privateKeyFile = " + keyPath + "\n"
	props := filepath.Join(dir, "OoklaServer.properties")
	if err := os.WriteFile(props, []byte(propsContent), 0644); err != nil {
		t.Fatal(err)
	}
	bin := daemonBin(t)
	cmd := exec.Command(bin, "-config", props, "-state", dir)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "STS_ROLE=node")
	logBuf := &syncBuf{}
	cmd.Stdout = logBuf
	cmd.Stderr = logBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()

	// wait for the plaintext plane (same port as TLS — official multiplex)
	deadline := time.Now().Add(15 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", "127.0.0.1:8080", time.Second)
		if err == nil {
			c.SetDeadline(time.Now().Add(2 * time.Second))
			c.Write([]byte("HI\n"))
			buf := make([]byte, 64)
			n, _ := c.Read(buf)
			c.Close()
			if n > 0 && len(buf[:n]) > 6 && string(buf[:6]) == "HELLO " {
				ready = true
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ready {
		t.Fatalf("daemon did not become ready; log: %s", logBuf.String())
	}

	// TLS stays up and serves EXACTLY the expired pair
	d := &net.Dialer{Timeout: 3 * time.Second}
	raw, err := d.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	raw.SetDeadline(time.Now().Add(5 * time.Second))
	tlsConn := tls.Client(raw, &tls.Config{InsecureSkipVerify: true, ServerName: "lab-u03-expired"})
	if err := tlsConn.Handshake(); err != nil {
		t.Fatalf("official parity: TLS must stay UP with the expired pair (reference 2.11.5.2 keeps serving); handshake failed: %v", err)
	}
	served := tlsConn.ConnectionState().PeerCertificates[0]
	tlsConn.Close()

	if hex.EncodeToString(served.Raw) != hex.EncodeToString(leafDER) {
		t.Fatalf("served leaf is NOT the configured expired pair (served CN=%q notAfter=%v) — the self-signed fallback diverges from the official keep-serving policy", served.Subject.CommonName, served.NotAfter.UTC())
	}
	if !time.Now().After(served.NotAfter) {
		t.Fatalf("sanity: served certificate is not expired (notAfter=%v) — the lab pair must be expired", served.NotAfter.UTC())
	}

	// the loud V20 5.3 expiry diagnostic (log-only, additive)
	logs := logBuf.String()
	if !strings.Contains(logs, "EXPIRED at") {
		t.Fatalf("the V20 5.3 loud expiry diagnostic is missing from the startup log; log: %s", logs)
	}
	if !strings.Contains(logs, "TLS context initialized using user-defined certificate") {
		t.Fatalf("custom-pair initialization line missing from the startup log; log: %s", logs)
	}
}
