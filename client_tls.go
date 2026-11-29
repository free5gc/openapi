package openapi

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/net/http2"
)

// ClientTLSConfigEnv is an opt-in path to a JSON file containing a pre-provisioned
// NF client identity and the trusted NRF server CA bundle.
const ClientTLSConfigEnv = "FREE5GC_SBI_TLS_CONFIG"

// HTTP2ClientTLSOptions identifies the NRF HTTPS origin and the files used for
// its mutual TLS connection. Relative paths in JSON are relative to that file.
type HTTP2ClientTLSOptions struct {
	CAFile   string `json:"caFile"`
	CertFile string `json:"certFile"`
	KeyFile  string `json:"keyFile"`
	NRFURI   string `json:"nrfUri"`
}

func readHTTP2ClientTLSOptions(path string) (HTTP2ClientTLSOptions, error) {
	var opts HTTP2ClientTLSOptions
	f, err := os.Open(path)
	if err != nil {
		return opts, fmt.Errorf("open client TLS configuration: %w", err)
	}
	defer f.Close()

	decoder := json.NewDecoder(io.LimitReader(f, 64*1024))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&opts); err != nil {
		return opts, fmt.Errorf("invalid client TLS configuration")
	}
	if err = decoder.Decode(new(any)); err != io.EOF {
		return opts, fmt.Errorf("client TLS configuration must contain exactly one JSON object")
	}

	for _, field := range []*string{&opts.CAFile, &opts.CertFile, &opts.KeyFile} {
		if *field != "" && !filepath.IsAbs(*field) {
			*field = filepath.Join(filepath.Dir(path), *field)
		}
	}
	return opts, nil
}

// LoadHTTP2ClientTLS returns a TLS configuration that verifies the server
// against the provisioned root CA and presents the pre-provisioned NF identity.
func LoadHTTP2ClientTLS(opts HTTP2ClientTLSOptions) (*tls.Config, error) {
	if opts.CAFile == "" || opts.CertFile == "" || opts.KeyFile == "" {
		return nil, fmt.Errorf("client TLS requires caFile, certFile and keyFile")
	}
	caPEM, err := os.ReadFile(opts.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read client TLS CA bundle: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("client TLS CA bundle contains no certificates")
	}
	identity, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load client TLS certificate/private key pair")
	}
	leaf, err := x509.ParseCertificate(identity.Certificate[0])
	if err != nil {
		return nil, fmt.Errorf("parse client TLS leaf certificate")
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) || !now.Before(leaf.NotAfter) {
		return nil, fmt.Errorf("client TLS certificate is outside its validity period")
	}
	clientAuth := false
	for _, usage := range leaf.ExtKeyUsage {
		if usage == x509.ExtKeyUsageClientAuth || usage == x509.ExtKeyUsageAny {
			clientAuth = true
			break
		}
	}
	if !clientAuth {
		return nil, fmt.Errorf("client TLS certificate must permit ClientAuth")
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		RootCAs:      roots,
		Certificates: []tls.Certificate{identity},
	}, nil
}

// scopedNRFOrigin requires an exact HTTPS origin; the host includes its port.
// Only requests for that origin can use the provisioned NF client identity.
func scopedNRFOrigin(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" ||
		u.User != nil || u.Opaque != "" || u.RawQuery != "" ||
		u.ForceQuery || u.Fragment != "" || u.RawFragment != "" ||
		(u.Path != "" && u.Path != "/") || u.RawPath != "" {
		return "", fmt.Errorf("nrfUri must be an HTTPS origin without credentials, path, query or fragment")
	}
	return u.Host, nil
}

type nrfScopedTransport struct {
	nrfHost     string
	secure      http.RoundTripper
	secureHTTP2 *http2.Transport
	normalHTTPS *http.Client
	normalHTTP  *http.Client
}

func (t *nrfScopedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.EqualFold(req.URL.Host, t.nrfHost) {
		if req.URL.Scheme != "https" {
			return nil, fmt.Errorf("configured NRF requires HTTPS")
		}
		resp, err := t.secure.RoundTrip(req)
		if err != nil || resp == nil {
			return resp, err
		}
		// Reject cross-origin and HTTPS-to-HTTP redirects at the transport
		// boundary, even when the caller overrides http.Client.CheckRedirect.
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			if location := resp.Header.Get("Location"); location != "" {
				next, parseErr := req.URL.Parse(location)
				if parseErr != nil || next.Scheme != "https" ||
					!strings.EqualFold(next.Host, t.nrfHost) {
					resp.Body.Close()
					return nil, fmt.Errorf("refuse NRF redirect to another origin or cleartext")
				}
			}
		}
		return resp, nil
	}

	switch req.URL.Scheme {
	case "https":
		return t.normalHTTPS.Transport.RoundTrip(req)
	case "http":
		return t.normalHTTP.Transport.RoundTrip(req)
	default:
		return nil, fmt.Errorf("unsupported scheme %q", req.URL.Scheme)
	}
}

func (t *nrfScopedTransport) CloseIdleConnections() {
	t.secureHTTP2.CloseIdleConnections()
	t.normalHTTPS.CloseIdleConnections()
	t.normalHTTP.CloseIdleConnections()
}

// ConfigureHTTP2ClientsWithTLS configures both shared and NFM clients to use
// the provisioned identity only when calling the configured NRF HTTPS origin.
// All unrelated SBI HTTP/HTTPS traffic keeps the existing transport policy.
// The optional verify setting controls ordinary HTTPS peers; the NRF is always
// verified against the supplied trusted CA and hostname.
func ConfigureHTTP2ClientsWithTLS(
	readIdleTimeout, pingTimeout time.Duration,
	opts HTTP2ClientTLSOptions,
	verifyOptions ...bool,
) error {
	if len(verifyOptions) > 1 {
		return fmt.Errorf("at most one verify argument is allowed")
	}
	if readIdleTimeout < 0 || pingTimeout < 0 {
		return fmt.Errorf("readIdleTimeout and pingTimeout must not be negative")
	}
	nrfHost, err := scopedNRFOrigin(opts.NRFURI)
	if err != nil {
		return err
	}
	tlsConfig, err := LoadHTTP2ClientTLS(opts)
	if err != nil {
		return err
	}

	defaultHTTP2ClientsMu.Lock()
	defer defaultHTTP2ClientsMu.Unlock()

	verify := defaultTLSVerify
	if len(verifyOptions) == 1 {
		verify = verifyOptions[0]
	}
	previous := []*http.Client{
		innerHTTP2Client, innerHTTP2CleartextClient,
		nfmHTTP2Client, nfmHTTP2CleartextClient,
	}
	makeClient := func(timeout time.Duration) *http.Client {
		secureHTTP2 := &http2.Transport{
			TLSClientConfig:  tlsConfig.Clone(),
			ReadIdleTimeout: readIdleTimeout,
			PingTimeout:     pingTimeout,
		}
		normalHTTPS := NewHttp2Client(true, verify, timeout, readIdleTimeout, pingTimeout)
		normalHTTP := NewHttp2Client(false, verify, timeout, readIdleTimeout, pingTimeout)
		return &http.Client{
			Timeout: timeout,
			Transport: &nrfScopedTransport{
				nrfHost:     nrfHost,
				secure:      otelhttp.NewTransport(secureHTTP2),
				secureHTTP2: secureHTTP2,
				normalHTTPS: normalHTTPS,
				normalHTTP:  normalHTTP,
			},
		}
	}

	innerHTTP2Client = makeClient(ClientTimeout)
	nfmHTTP2Client = makeClient(NfmClientTimeout)
	innerHTTP2CleartextClient = innerHTTP2Client
	nfmHTTP2CleartextClient = nfmHTTP2Client
	innerHTTP2CleartextClientInstance = nil
	nfmHTTP2CleartextClientInstance = nil
	defaultReadIdleTimeout = readIdleTimeout
	defaultPingTimeout = pingTimeout
	defaultTLSVerify = verify
	defaultMutualTLS = true
	for _, client := range previous {
		client.CloseIdleConnections()
	}
	return nil
}
