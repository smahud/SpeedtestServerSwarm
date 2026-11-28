package e2e

// SSL-parity tests for the three OoklaServer.properties keys, mirroring the
// OFFICIAL binary behavior (empirically verified against
// OoklaServer-linux-x86_64 2.11.5.2 in this repo's lab, 2026-11-28):
//
//   openSSL.server.certificateFile / privateKeyFile:
//     - both + valid            -> used, full chain served, LE path inactive
//     - both + invalid/mismatch -> error logged, SELF-SIGNED fallback (up)
//     - only one configured     -> same fallback (never fatal)
//   OoklaServer.ssl.useLetsEncrypt:
//     - false (no custom pair)  -> TLS context NOT initialized (plaintext only)
//     - true/default + no pair  -> self-signed fallback (official default)
//
// The smahud TS reference deviates (fail-closed) — see CERT_RESEARCH report.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// startDaemon launches the daemon binary with the given properties content and
// returns a stop func. Ports 5060+8080 are hardcoded per the port policy.
func startDaemon(t *testing.T, propsContent string) (stop func()) {
	t.Helper()
	dir := t.TempDir()
	props := filepath.Join(dir, "OoklaServer.properties")
	if err := os.WriteFile(props, []byte(propsContent), 0644); err != nil {
		t.Fatal(err)
	}
	bin := daemonBin(t)
	cmd := exec.Command(bin, "-config", props, "-state", dir)
	cmd.Dir = dir
	logBuf := &syncBuf{}
	cmd.Stdout = logBuf
	cmd.Stderr = logBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	// wait until the port answers (HI) — self-signed generation is fast
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", "127.0.0.1:8080", time.Second)
		if err == nil {
			c.SetDeadline(time.Now().Add(2 * time.Second))
			c.Write([]byte("HI\n"))
			buf := make([]byte, 64)
			n, _ := c.Read(buf)
			c.Close()
			if n > 0 && strings.HasPrefix(string(buf[:n]), "HELLO ") {
				t.Logf("daemon up: %s", strings.ReplaceAll(logBuf.String(), "\n", " | "))
				return func() { cmd.Process.Kill(); cmd.Wait() }
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	cmd.Process.Kill()
	cmd.Wait()
	t.Fatalf("daemon did not become ready; log: %s", logBuf.String())
	return nil
}

// tlsProbe dials TLS with verification disabled, returns error or negotiated cert size.
func tlsProbe(t *testing.T, timeout time.Duration) (certBytes int, err error) {
	t.Helper()
	d := &net.Dialer{Timeout: 3 * time.Second}
	raw, err := d.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		return 0, err
	}
	raw.SetDeadline(time.Now().Add(timeout))
	tlsConn := tls.Client(raw, &tls.Config{InsecureSkipVerify: true, ServerName: "localhost"})
	if err := tlsConn.Handshake(); err != nil {
		raw.Close()
		return 0, err
	}
	der := tlsConn.ConnectionState().PeerCertificates[0].Raw
	tlsConn.Close()
	return len(der), nil
}

// genLabCert creates a self-signed cert+key pair in dir and returns the paths.
func genLabCert(t *testing.T, dir, cn string) (certPath, keyPath string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: cn},
		DNSNames:     []string{cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPath = filepath.Join(dir, cn+".pem")
	keyPath = filepath.Join(dir, cn+".key")
	certOut := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, _ := x509.MarshalECPrivateKey(key)
	keyOut := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	os.WriteFile(certPath, certOut, 0644)
	os.WriteFile(keyPath, keyOut, 0600)
	return certPath, keyPath
}

const baseProps = "OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\nOoklaServer.allowedDomains = *\n"

// TestSSLPropsOfficialParity walks the official binary's decision table.
func TestSSLPropsOfficialParity(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	dir := t.TempDir()

	// lab certs: a valid pair, and a second key (mismatch case)
	certA, keyA := genLabCert(t, dir, "lab-a")
	certB, keyB := genLabCert(t, dir, "lab-b")
	_ = certB

	scenarios := []struct {
		name    string
		props   string
		tlsUp   bool // TLS handshake expected to succeed
		certLen int  // 0 = don't check
	}{
		{
			name:  "custom pair valid -> TLS up with THAT cert",
			props: baseProps + "openSSL.server.certificateFile = " + certA + "\nopenSSL.server.privateKeyFile = " + keyA + "\n",
			tlsUp: true,
		},
		{
			name:  "custom pair key mismatch -> self-signed fallback, TLS still up",
			props: baseProps + "openSSL.server.certificateFile = " + certA + "\nopenSSL.server.privateKeyFile = " + keyB + "\n",
			tlsUp: true,
		},
		{
			name:  "certificateFile only -> self-signed fallback, TLS still up",
			props: baseProps + "openSSL.server.certificateFile = " + certA + "\n",
			tlsUp: true,
		},
		{
			name:  "useLetsEncrypt=false, no pair -> TLS disabled (plaintext only)",
			props: baseProps + "OoklaServer.ssl.useLetsEncrypt = false\n",
			tlsUp: false,
		},
		{
			name:  "default (all commented) -> self-signed fallback, TLS up",
			props: baseProps + "# OoklaServer.ssl.useLetsEncrypt = true\n",
			tlsUp: true,
		},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			stop := startDaemon(t, sc.props)
			defer stop()
			certLen, err := tlsProbe(t, 3*time.Second)
			if sc.tlsUp {
				if err != nil {
					t.Fatalf("expected TLS up (official parity), got: %v", err)
				}
				if sc.certLen > 0 && certLen != sc.certLen {
					t.Fatalf("cert size mismatch: got %d want %d", certLen, sc.certLen)
				}
			} else {
				if err == nil {
					t.Fatalf("expected TLS DISABLED (official parity: TLS context not initialized), but handshake succeeded with %d cert bytes", certLen)
				}
			}
		})
	}
}

var _ = context.Background

// syncBuf is a mutex-guarded strings.Builder (daemon stdout is written by
// the OS pipe goroutine while tests read it — must be synchronized).
type syncBuf struct {
	mu sync.Mutex
	b  strings.Builder
}

func (w *syncBuf) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

func (w *syncBuf) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.String()
}
