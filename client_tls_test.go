package openapi

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func TestProvisionedHTTP2Clients(t *testing.T) {
	oldRead, oldPing, oldVerify := defaultReadIdleTimeout, defaultPingTimeout, defaultTLSVerify
	t.Setenv(ClientTLSConfigEnv, "")
	t.Cleanup(func() {
		os.Unsetenv(ClientTLSConfigEnv)
		require.NoError(t, ConfigureHTTP2Clients(oldRead, oldPing, oldVerify))
	})
	dir := t.TempDir()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	require.NoError(t, err)
	ca, err = x509.ParseCertificate(der)
	require.NoError(t, err)
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	caFile := filepath.Join(dir, "ca.pem")
	require.NoError(t, os.WriteFile(caFile, caPEM, 0o600))
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	issue := func(serial int64, client bool, ip string) (tls.Certificate, []byte, []byte) {
		leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		require.NoError(t, err)
		usage := x509.ExtKeyUsageServerAuth
		if client {
			usage = x509.ExtKeyUsageClientAuth
		}
		leaf := &x509.Certificate{SerialNumber: big.NewInt(serial), NotBefore: time.Now().Add(-time.Hour),
			NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}, IPAddresses: []net.IP{net.ParseIP(ip)}}
		der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, key)
		require.NoError(t, err)
		keyDER, err := x509.MarshalPKCS8PrivateKey(leafKey)
		require.NoError(t, err)
		certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
		keyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
		identity, err := tls.X509KeyPair(certPEM, keyPEM)
		require.NoError(t, err)
		return identity, certPEM, keyPEM
	}
	_, certPEM, keyPEM := issue(2, true, "127.0.0.1")
	certFile, keyFile := filepath.Join(dir, "nf.pem"), filepath.Join(dir, "nf.key")
	require.NoError(t, os.WriteFile(certFile, certPEM, 0o600))
	require.NoError(t, os.WriteFile(keyFile, keyPEM, 0o600))
	opts := HTTP2ClientTLSOptions{CAFile: caFile, CertFile: certFile, KeyFile: keyFile}
	var calls atomic.Int32
	serverCert, _, _ := issue(3, false, "127.0.0.1")
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || len(r.TLS.VerifiedChains) == 0 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		calls.Add(1)
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "http://127.0.0.1:1", http.StatusTemporaryRedirect)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	ts.EnableHTTP2 = true
	ts.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{serverCert}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots}
	ts.StartTLS()
	defer ts.Close()
	opts.NRFURI = ts.URL
	configJSON, err := json.Marshal(HTTP2ClientTLSOptions{CAFile: "ca.pem", CertFile: "nf.pem", KeyFile: "nf.key", NRFURI: ts.URL})
	require.NoError(t, err)
	configPath := filepath.Join(dir, "tls.json")
	require.NoError(t, os.WriteFile(configPath, configJSON, 0o600))
	t.Setenv(ClientTLSConfigEnv, configPath)
	require.ErrorContains(t, ConfigureHTTP2Clients(time.Second, time.Second, false), "verification")
	require.NoError(t, ConfigureHTTP2Clients(time.Second, time.Second, true))
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	resp, err := CallAPI(&clientTestConfiguration{}, request)
	require.NoError(t, err)
	require.Equal(t, 204, resp.StatusCode)
	require.NoError(t, resp.Body.Close())
	secureReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	resp, err = NewNfmHttp2Client(true).Do(secureReq)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, int32(2), calls.Load())
	// Provisioning mTLS for the NRF must not break plain HTTP calls to other NFs.
	otherNF := httptest.NewServer(h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			t.Error("ordinary HTTP NF unexpectedly used TLS")
		}
		w.WriteHeader(http.StatusNoContent)
	}), &http2.Server{}))
	defer otherNF.Close()
	otherSimpleReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet, otherNF.URL, nil)
	require.NoError(t, err)
	resp, err = NewNfmHttp2Client(false).Do(otherSimpleReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.NoError(t, resp.Body.Close())
	otherReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet, otherNF.URL, nil)
	require.NoError(t, err)
	resp, err = CallAPI(&clientTestConfiguration{}, otherReq)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	require.NoError(t, resp.Body.Close())
	downgradeReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"http://"+strings.TrimPrefix(ts.URL, "https://"), nil)
	require.NoError(t, err)
	_, err = NewNfmHttp2Client(false).Do(downgradeReq)
	require.ErrorContains(t, err, "requires HTTPS")
	redirectReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL+"/redirect", nil)
	require.NoError(t, err)
	_, err = NewNfmHttp2Client(true).Do(redirectReq)
	require.ErrorContains(t, err, "refuse NRF redirect")
	// A trusted signer cannot excuse a wrong server hostname/IP SAN.
	wrongCert, _, _ := issue(4, false, "192.0.2.1")
	wrong := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("wrong-SAN server was reached") }))
	wrong.EnableHTTP2 = true
	wrong.TLS = &tls.Config{Certificates: []tls.Certificate{wrongCert}}
	wrong.StartTLS()
	defer wrong.Close()
	wrongReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet, wrong.URL, nil)
	require.NoError(t, err)
	_, err = NewNfmHttp2Client(true).Do(wrongReq)
	require.Error(t, err)
	unknown := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("untrusted server was reached") }))
	unknown.EnableHTTP2 = true
	unknown.StartTLS()
	defer unknown.Close()
	unknownReq, err := http.NewRequestWithContext(context.Background(), http.MethodGet, unknown.URL, nil)
	require.NoError(t, err)
	_, err = NewNfmHttp2Client(true).Do(unknownReq)
	require.Error(t, err)
	// Invalid provisioning must leave the previously working clients intact.
	bad := opts
	bad.KeyFile = caFile
	require.Error(t, ConfigureHTTP2ClientsWithTLS(time.Second, time.Second, bad))
	secureReq, err = http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL, nil)
	require.NoError(t, err)
	resp, err = NewNfmHttp2Client(true).Do(secureReq)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	for _, content := range []string{`{"unknown":true}`, `{} {}`, `{"keyFile":"do-not-log-this-secret",`} {
		require.NoError(t, os.WriteFile(configPath, []byte(content), 0o600))
		err = ConfigureHTTP2Clients(time.Second, time.Second, true)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "do-not-log-this-secret")
	}
}
