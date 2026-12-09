package openapi_test

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/http2"

	"github.com/free5gc/openapi"
	"github.com/free5gc/openapi/models"
	"github.com/free5gc/openapi/nrf/NFMgmt"
	"github.com/free5gc/openapi/oauth"
	"github.com/free5gc/openapi/testutil"
)

func TestOAuthMutualTLSFlow(t *testing.T) {
	f := testutil.NewTLS(t)
	var tokens, services atomic.Int32
	nrf := f.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NotEmpty(t, r.TLS.VerifiedChains)
		tokens.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"fixture-token","token_type":"Bearer","expires_in":60}`))
	}))
	producer := f.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, openapi.VerifyOAuthClientCertificate(r.TLS))
		require.Equal(t, "Bearer fixture-token", r.Header.Get("Authorization"))
		services.Add(1)
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "http://127.0.0.1:1", http.StatusTemporaryRedirect)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	f.Configure(t, nrf.URL)
	ctx, _, err := oauth.GetTokenCtx(oauth.TokenRequest{
		ConsumerNFInstanceID: "consumer", ConsumerNFType: models.Nrf_NFMgmt_NFType_AMF,
		TargetNFType: models.Nrf_NFMgmt_NFType_AUSF, NRFURI: nrf.URL, Scope: "nausf-auth",
	})
	require.NoError(t, err)
	cfg := NFMgmt.NewConfiguration()
	// Even an explicit custom client cannot bypass the OAuth TLS policy.
	cfg.SetHTTPClient(&http.Client{})
	for _, path := range []string{"/service", "/redirect"} {
		req, err := openapi.PrepareRequest(ctx, cfg, producer.URL+path, http.MethodGet,
			nil, map[string]string{}, nil, nil, "", "", nil)
		require.NoError(t, err)
		resp, err := openapi.CallAPI(cfg, req)
		if path == "/redirect" {
			require.Error(t, err)
			if resp != nil {
				_ = resp.Body.Close()
			}
		} else {
			require.NoError(t, err)
			require.Equal(t, http.StatusNoContent, resp.StatusCode)
			_ = resp.Body.Close()
		}
	}
	require.Equal(t, int32(1), tokens.Load())
	require.Equal(t, int32(2), services.Load())
	_, _, err = oauth.GetTokenCtx(oauth.TokenRequest{
		ConsumerNFInstanceID: "consumer", ConsumerNFType: models.Nrf_NFMgmt_NFType_AMF,
		TargetNFType: models.Nrf_NFMgmt_NFType_AUSF,
		NRFURI:       strings.Replace(nrf.URL, "https:", "http:", 1), Scope: "nausf-auth",
	})
	require.Error(t, err)
	req := httptest.NewRequest(http.MethodGet, "http://producer.example/service", nil)
	req.Header.Set("Authorization", "Bearer fixture-token")
	_, err = openapi.CallAPI(cfg, req)
	require.Error(t, err)
}

func TestOAuthTLSDoesNotRequireCertificatesForOrdinaryRoutes(t *testing.T) {
	f := testutil.NewTLS(t)
	f.Configure(t, "https://nrf.example")
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/protected" {
			if err := openapi.VerifyOAuthClientCertificate(r.TLS); err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	openapi.ConfigureOAuthServerTLS(s.Config)
	require.NoError(t, http2.ConfigureServer(s.Config, &http2.Server{}))
	s.TLS = s.Config.TLSConfig.Clone()
	s.TLS.Certificates = []tls.Certificate{f.Certificate}
	s.EnableHTTP2 = true
	s.StartTLS()
	defer s.Close()
	foreign := testutil.NewTLS(t)
	for _, tc := range []struct {
		name            string
		certificates    []tls.Certificate
		protectedStatus int
	}{
		{"no certificate", nil, http.StatusUnauthorized},
		{"trusted", []tls.Certificate{f.Certificate}, http.StatusNoContent},
		{"untrusted", []tls.Certificate{foreign.Certificate}, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transport := &http2.Transport{TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12, RootCAs: f.Roots,
				// Explicit callback also exercises an unsolicited/untrusted chain.
				GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
					if len(tc.certificates) == 0 {
						return &tls.Certificate{}, nil
					}
					return &tc.certificates[0], nil
				},
			}}
			defer transport.CloseIdleConnections()
			client := &http.Client{Transport: transport, Timeout: time.Second}
			for _, path := range []string{"/ordinary", "/protected"} {
				req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, s.URL+path, nil)
				require.NoError(t, err)
				resp, err := client.Do(req)
				require.NoError(t, err)
				want := http.StatusNoContent
				if path == "/protected" {
					want = tc.protectedStatus
				}
				require.Equal(t, want, resp.StatusCode)
				_ = resp.Body.Close()
			}
		})
	}
	plain := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	plain.Config.Protocols = new(http.Protocols)
	plain.Config.Protocols.SetUnencryptedHTTP2(true)
	plain.Start()
	defer plain.Close()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, plain.URL, nil)
	require.NoError(t, err)
	resp, err := openapi.CallAPI(NFMgmt.NewConfiguration(), req)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	_ = resp.Body.Close()
}

func TestOAuthTLSConfigurationFailuresPreserveClients(t *testing.T) {
	f := testutil.NewTLS(t)
	f.Configure(t, "https://nrf.example")
	opts := f.Options
	opts.NRFURI = "https://nrf.example"
	require.Error(t, openapi.ConfigureHTTP2ClientsWithTLS(time.Second, time.Second, opts, false))
	opts.KeyFile = "missing-key"
	require.Error(t, openapi.ConfigureHTTP2ClientsWithTLS(time.Second, time.Second, opts, true))
	require.NoError(t, openapi.ValidateOAuthTLS("https", "https://nrf.example"))
	require.Error(t, openapi.ValidateOAuthTLS("http", "https://nrf.example"))
	require.Error(t, openapi.ValidateOAuthTLS("https", "https://other.example"))
	require.NoError(t, openapi.ConfigureHTTP2Clients(time.Second, time.Second, true))
	require.Error(t, openapi.ValidateOAuthTLS("https", "https://nrf.example"))
}

func TestOAuthRejectsServerWithoutClientAuthentication(t *testing.T) {
	f := testutil.NewTLS(t)
	var requests atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	server.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{f.Certificate}}
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	f.Configure(t, server.URL)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer secret")
	_, err = openapi.CallAPI(NFMgmt.NewConfiguration(), req)
	require.ErrorContains(t, err, "did not request a TLS client certificate")
	require.Zero(t, requests.Load(), "credentials must not reach the HTTP handler")
}
