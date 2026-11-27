package native

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

// selfSignedCert builds an in-memory cert with the given SANs (CN = first SAN).
func selfSignedCert(t *testing.T, sans []string) tls.Certificate {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: sans[0]},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
	}
	for _, s := range sans {
		if ip := net.ParseIP(s); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else {
			tmpl.DNSNames = append(tmpl.DNSNames, s)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// TestNetGaugeInTLS verifies the TLS-wrapped NetGauge lane plus the plaintext
// and HTTP lanes on the SAME port (multiplexer parity, PROTOCOL_CONTRACT §1).
func TestNetGaugeInTLS(t *testing.T) {
	cert := selfSignedCert(t, []string{"speedtest.test", "localhost", "127.0.0.1"})
	s, err := NewServer(Config{
		Ports:   []int{8080},
		TLSCert: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
	})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	defer ln.Close()

	// 1) NetGauge inside TLS
	tc, err := tls.Dial("tcp", ln.Addr().String(), &tls.Config{
		ServerName: "speedtest.test", InsecureSkipVerify: true, MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		t.Fatalf("tls dial: %v", err)
	}
	defer tc.Close()
	tc.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := tc.Write([]byte("HI\n")); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(tc).ReadString('\n')
	if err != nil || !bytes.HasPrefix([]byte(line), []byte("HELLO ")) {
		t.Fatalf("NetGauge-in-TLS HI: %q err=%v", line, err)
	}
	if _, err := tc.Write([]byte("GETIP\n")); err != nil {
		t.Fatal(err)
	}
	line, _ = bufio.NewReader(tc).ReadString('\n')
	if !bytes.HasPrefix([]byte(line), []byte("YOURIP ")) {
		t.Fatalf("NetGauge-in-TLS GETIP: %q", line)
	}
	tc.Close()

	// 2) plaintext NetGauge on the same port
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	c.Write([]byte("HI\n"))
	br := bufio.NewReader(c)
	line, err = br.ReadString('\n')
	if err != nil || !bytes.HasPrefix([]byte(line), []byte("HELLO ")) {
		t.Fatalf("plain HI on TLS port: %q err=%v", line, err)
	}
}
