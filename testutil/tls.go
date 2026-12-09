// Package testutil provides TLS fixtures for the OpenAPI and NF regression tests.
package testutil

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/free5gc/openapi"
)

// TLS provisions independent trust and identity material for one test.
type TLS struct {
	Options     openapi.HTTP2ClientTLSOptions
	Certificate tls.Certificate
	Roots       *x509.CertPool
}

func NewTLS(t testing.TB) *TLS {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca, err = x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), NotBefore: ca.NotBefore, NotAfter: ca.NotAfter,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, DNSNames: []string{"localhost"},
		URIs: []*url.URL{{Scheme: "urn", Opaque: "uuid:11111111-1111-4111-8111-111111111111"}},
	}
	der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err = x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	f := &TLS{Options: openapi.HTTP2ClientTLSOptions{
		CAFile: filepath.Join(dir, "ca.pem"), CertFile: filepath.Join(dir, "nf.pem"),
		KeyFile: filepath.Join(dir, "nf.key"),
	}, Certificate: tls.Certificate{Certificate: [][]byte{der, caDER}, PrivateKey: key, Leaf: leaf},
		Roots: x509.NewCertPool(),
	}
	f.Roots.AddCert(ca)
	for path, block := range map[string]*pem.Block{
		f.Options.CAFile:   {Type: "CERTIFICATE", Bytes: caDER},
		f.Options.CertFile: {Type: "CERTIFICATE", Bytes: der},
		f.Options.KeyFile:  {Type: "PRIVATE KEY", Bytes: keyDER},
	} {
		if err := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *TLS) Configure(t testing.TB, nrfURI string) {
	t.Helper()
	opts := f.Options
	opts.NRFURI = nrfURI
	if err := openapi.ConfigureHTTP2ClientsWithTLS(time.Second, time.Second, opts, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := openapi.ConfigureHTTP2Clients(openapi.TransportReadIdleTimeout, openapi.TransportPingTimeout); err != nil {
			t.Error(err)
		}
	})
}

// ConnectionState is a fixture for route unit tests. Handshake behavior is
// covered separately with Server and actual HTTP/2 TLS connections.
func (f *TLS) ConnectionState() *tls.ConnectionState {
	return &tls.ConnectionState{
		Version: tls.VersionTLS13, HandshakeComplete: true,
		PeerCertificates: []*x509.Certificate{f.Certificate.Leaf},
	}
}

func (f *TLS) Server(t testing.TB, handler http.Handler) *httptest.Server {
	t.Helper()
	s := httptest.NewUnstartedServer(handler)
	s.EnableHTTP2 = true
	s.TLS = &tls.Config{
		MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{f.Certificate},
		ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: f.Roots,
	}
	s.StartTLS()
	t.Cleanup(s.Close)
	f.Configure(t, s.URL)
	return s
}
