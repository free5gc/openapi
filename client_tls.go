package openapi

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/net/http2"
)

// HTTP2ClientTLSOptions is supplied by the NF's existing configuration. CAFile
// opts in to mTLS; CertFile and KeyFile may also serve the NF's HTTPS listener.
// NRFURI scopes pre-registration mTLS to the configured NRF. Bearer and token
// requests use mTLS regardless of their destination; ordinary traffic does not.
type HTTP2ClientTLSOptions struct {
	CAFile   string
	CertFile string
	KeyFile  string
	NRFURI   string
}

// These values share defaultHTTP2ClientsMu and are replaced only during startup.
var (
	oauthHTTP2Client *http.Client
	oauthTLSConfig   *tls.Config
	oauthNRFOrigin   string
)

// RequireHTTPS validates a transport destination before credentials are sent.
func RequireHTTPS(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return fmt.Errorf("OAuth requires an HTTPS URI without userinfo or fragment")
	}
	return nil
}

// ConfigureHTTP2ClientsWithTLS keeps ordinary traffic on the existing clients.
// The separate mTLS pool prevents OAuth requests reusing unauthenticated TLS
// connections. Configure it before constructing API clients or serving traffic.
// The certificate loading approach follows free5gc/openapi PR #95; configuration
// is supplied explicitly rather than through its JSON/environment entry point.
func ConfigureHTTP2ClientsWithTLS(
	readIdleTimeout, pingTimeout time.Duration, opts HTTP2ClientTLSOptions, verify bool,
) error {
	if opts.CAFile == "" {
		return ConfigureHTTP2Clients(readIdleTimeout, pingTimeout, verify)
	}
	if !verify {
		return fmt.Errorf("OAuth mutual TLS requires tls.verify=true")
	}
	if readIdleTimeout < 0 || pingTimeout < 0 {
		return fmt.Errorf("readIdleTimeout and pingTimeout must not be negative")
	}
	if err := RequireHTTPS(opts.NRFURI); err != nil {
		return err
	}
	nrf, _ := url.Parse(opts.NRFURI)
	if nrf.RawQuery != "" || nrf.ForceQuery || (nrf.Path != "" && nrf.Path != "/") {
		return fmt.Errorf("NRF URI must be an HTTPS origin")
	}
	caPEM, err := os.ReadFile(opts.CAFile)
	if err != nil {
		return fmt.Errorf("read SBI TLS CA: %w", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return fmt.Errorf("SBI TLS CA file contains no certificates")
	}
	identity, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
	if err != nil {
		return fmt.Errorf("load SBI TLS certificate/private key: %w", err)
	}
	leaf, err := x509.ParseCertificate(identity.Certificate[0])
	if err != nil {
		return fmt.Errorf("parse SBI TLS certificate: %w", err)
	}
	if time.Now().Before(leaf.NotBefore) || !time.Now().Before(leaf.NotAfter) {
		return fmt.Errorf("SBI TLS certificate is outside its validity period")
	}
	// An absent EKU is unrestricted under X.509; otherwise ClientAuth or Any
	// must be present. The peer verifies the supplied chain during the handshake.
	clientAuth := len(leaf.ExtKeyUsage) == 0 && len(leaf.UnknownExtKeyUsage) == 0
	for _, usage := range leaf.ExtKeyUsage {
		clientAuth = clientAuth || usage == x509.ExtKeyUsageClientAuth || usage == x509.ExtKeyUsageAny
	}
	if !clientAuth {
		return fmt.Errorf("SBI TLS certificate does not permit client authentication")
	}
	identity.Leaf = leaf
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12, RootCAs: roots, Certificates: []tls.Certificate{identity},
	}
	client := &http.Client{
		Timeout: ClientTimeout,
		Transport: otelhttp.NewTransport(&http2.Transport{
			TLSClientConfig: tlsConfig, ReadIdleTimeout: readIdleTimeout, PingTimeout: pingTimeout,
			DialTLSContext: func(ctx context.Context, network, addr string, config *tls.Config) (net.Conn, error) {
				// A server that never asks for a client certificate has not
				// established mTLS. Detect that before sending the token/body.
				connectionConfig := config.Clone()
				presented := false
				connectionConfig.GetClientCertificate = func(info *tls.CertificateRequestInfo) (*tls.Certificate, error) {
					if err := info.SupportsCertificate(&identity); err != nil {
						return nil, err
					}
					presented = true
					return &identity, nil
				}
				dialer := &tls.Dialer{Config: connectionConfig}
				conn, err := dialer.DialContext(ctx, network, addr)
				if err != nil {
					return nil, err
				}
				if conn.(*tls.Conn).ConnectionState().NegotiatedProtocol != http2.NextProtoTLS {
					_ = conn.Close()
					return nil, fmt.Errorf("OAuth peer did not negotiate HTTP/2")
				}
				if !presented {
					_ = conn.Close()
					return nil, fmt.Errorf("OAuth peer did not request a TLS client certificate")
				}
				return conn, nil
			},
		}),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			if err := RequireHTTPS(req.URL.String()); err != nil {
				return err
			}
			if len(via) > 0 && !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
				return fmt.Errorf("refuse OAuth redirect to another origin")
			}
			return nil
		},
	}
	// Validate all material before replacing any existing client configuration.
	if err := ConfigureHTTP2Clients(readIdleTimeout, pingTimeout, verify); err != nil {
		return err
	}
	defaultHTTP2ClientsMu.Lock()
	defer defaultHTTP2ClientsMu.Unlock()
	oauthHTTP2Client, oauthTLSConfig, oauthNRFOrigin = client, tlsConfig, nrf.Host
	return nil
}

// ValidateOAuthTLS is called before adopting NRF's OAuth requirement. It also
// checks the configured NRF origin so aliases cannot silently bypass mTLS.
func ValidateOAuthTLS(localScheme, nrfURI string) error {
	if localScheme != "https" {
		return fmt.Errorf("OAuth requires sbi.scheme=https")
	}
	if err := RequireHTTPS(nrfURI); err != nil {
		return err
	}
	u, _ := url.Parse(nrfURI)
	defaultHTTP2ClientsMu.RLock()
	defer defaultHTTP2ClientsMu.RUnlock()
	if !defaultTLSVerify || oauthTLSConfig == nil || oauthHTTP2Client == nil {
		return fmt.Errorf("OAuth requires tls.verify=true and configured SBI mutual TLS")
	}
	if !strings.EqualFold(u.Host, oauthNRFOrigin) {
		return fmt.Errorf("OAuth NRF URI differs from the configured mutual TLS origin")
	}
	return nil
}

// ConfigureOAuthServerTLS requests a certificate without rejecting unrelated
// routes whose clients have none. OAuth middleware MUST call
// VerifyOAuthClientCertificate before granting access. RequestClientCert still
// verifies possession of the peer's private key in the TLS handshake; trust is
// checked at the protected route, including on reused HTTP/2 connections.
func ConfigureOAuthServerTLS(server *http.Server) {
	defaultHTTP2ClientsMu.RLock()
	defer defaultHTTP2ClientsMu.RUnlock()
	if oauthTLSConfig == nil {
		return
	}
	if server.TLSConfig == nil {
		server.TLSConfig = &tls.Config{}
	} else {
		server.TLSConfig = server.TLSConfig.Clone()
	}
	if server.TLSConfig.ClientAuth == tls.NoClientCert {
		server.TLSConfig.ClientAuth = tls.RequestClientCert
	}
	server.TLSConfig.ClientCAs = oauthTLSConfig.RootCAs
}

// VerifyOAuthClientCertificate validates the actual TLS peer, never proxy
// headers or certificates supplied in the HTTP body. JWT authorization remains
// the caller's responsibility after transport authentication succeeds.
func VerifyOAuthClientCertificate(state *tls.ConnectionState) error {
	if state == nil || !state.HandshakeComplete || state.Version < tls.VersionTLS12 || len(state.PeerCertificates) == 0 {
		return fmt.Errorf("OAuth requires a TLS client certificate")
	}
	defaultHTTP2ClientsMu.RLock()
	config := oauthTLSConfig
	defaultHTTP2ClientsMu.RUnlock()
	if config == nil {
		return fmt.Errorf("OAuth client certificate trust is not configured")
	}
	intermediates := x509.NewCertPool()
	for _, cert := range state.PeerCertificates[1:] {
		intermediates.AddCert(cert)
	}
	_, err := state.PeerCertificates[0].Verify(x509.VerifyOptions{
		Roots: config.RootCAs, Intermediates: intermediates,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	})
	if err != nil {
		return fmt.Errorf("verify OAuth TLS client certificate: %w", err)
	}
	return nil
}
