package openapi

import (
	"context"
	tlsX509 "crypto/x509"
	"errors"
	"fmt"
	"io"
	tlsLog "log"
	"net/http"
	"net/http/cookiejar"
	tlsServer "net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/free5gc/openapi/mediatype/multipart"
	"github.com/free5gc/openapi/models"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type clientTestRoundTripper func(*http.Request) (*http.Response, error)

func (f clientTestRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type clientTestTransport struct {
	marker string
}

func (t *clientTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return clientTestResponse(request, http.StatusNoContent, nil), nil
}

type clientTestConfiguration struct {
	httpClient *http.Client
	metrics    RequestMetricsHook
}

func (c *clientTestConfiguration) BasePath() string                 { return "" }
func (c *clientTestConfiguration) Host() string                     { return "" }
func (c *clientTestConfiguration) UserAgent() string                { return "" }
func (c *clientTestConfiguration) DefaultHeader() map[string]string { return nil }
func (c *clientTestConfiguration) HTTPClient() *http.Client         { return c.httpClient }
func (c *clientTestConfiguration) Metrics() RequestMetricsHook      { return c.metrics }

type redirectClientTestConfiguration struct {
	*clientTestConfiguration
	policy RedirectPolicy
}

func (c *redirectClientTestConfiguration) RedirectPolicy() RedirectPolicy {
	return c.policy
}

// Regression test: all HTTP clients must wrap their transport with otelhttp.NewTransport
// so that trace IDs are propagated in outgoing requests. If this breaks,
// downstream services will not receive the traceparent header and cross-service tracing fails.
func TestTransport_WrapsWithOtelTransport(t *testing.T) {
	t.Run("HTTP2CleartextClient.SetTransport", func(t *testing.T) {
		h2c := &HTTP2CleartextClient{client: &http.Client{}}
		h2c.SetTransport(1*time.Second, 2*time.Second, nil)

		_, ok := h2c.client.Transport.(*otelhttp.Transport)
		require.True(t, ok,
			"Transport must be *otelhttp.Transport to propagate trace IDs; "+
				"raw http2.Transport was set instead")
	})

	t.Run("NewHttp2Client", func(t *testing.T) {
		c := NewHttp2Client(false, false, 5*time.Second, 1*time.Second, 2*time.Second)

		_, ok := c.Transport.(*otelhttp.Transport)
		require.True(t, ok,
			"Transport must be *otelhttp.Transport to propagate trace IDs; "+
				"raw http2.Transport was set instead")
	})
}

func TestParameterToString(t *testing.T) {
	var testCases = []struct {
		name   string
		obj    interface{}
		format string
		para   string
	}{
		{
			name:   "strings csv",
			obj:    []string{"red", "blue", "yellow"},
			format: "csv",
			para:   "red,blue,yellow",
		},
		{
			name:   "strings pipes",
			obj:    []string{"red", "blue", "yellow"},
			format: "pipes",
			para:   "red|blue|yellow",
		},
		{
			name:   "strings ssv",
			obj:    []string{"red", "blue", "yellow"},
			format: "ssv",
			para:   "red blue yellow",
		},
		{
			name:   "strings json",
			obj:    []string{"red", "blue", "yellow"},
			format: "application/json",
			para:   "[\"red\",\"blue\",\"yellow\"]",
		},
		{
			name: "obj json",
			obj: struct {
				Name   string `json:"name"`
				Age    int    `json:"age"`
				Active bool   `json:"active"`
			}{
				Name:   "free5GC",
				Age:    3,
				Active: true,
			},
			format: "application/json",
			para:   "{\"name\":\"free5GC\",\"age\":3,\"active\":true}",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			para := ParameterToString(tc.obj, tc.format)
			require.Equal(t, tc.para, para)
		})
	}
}

func getStrPtr(s string) *string {
	return &s
}

func TestAddQueryParams(t *testing.T) {
	var testCases = []struct {
		name             string
		obj              any
		format           string
		queryParamString string
	}{
		{
			name:             "string multi",
			obj:              "red",
			format:           "multi",
			queryParamString: "color=red",
		},
		{
			name:             "string ptr multi",
			obj:              getStrPtr("red"),
			format:           "multi",
			queryParamString: "color=red",
		},
		{
			name:             "strings multi",
			obj:              []string{"red", "blue", "yellow"},
			format:           "multi",
			queryParamString: "color=red&color=blue&color=yellow",
		},
		{
			// TS 29.501 clause 5.3.13: the separators are not escaped.
			name:             "strings csv",
			obj:              []string{"red", "blue", "yellow"},
			format:           "csv",
			queryParamString: "color=red,blue,yellow",
		},
		{
			// TS 29.501 clause 5.3.13: a comma inside a value is escaped.
			name:             "strings csv with a comma in a value",
			obj:              []string{"dark,red", "blue"},
			format:           "csv",
			queryParamString: "color=dark%2Cred,blue",
		},
		{
			name:             "strings csv with a space in a value",
			obj:              []string{"dark red", "blue"},
			format:           "csv",
			queryParamString: "color=dark+red,blue",
		},
		{
			name:             "one string csv",
			obj:              []string{"red"},
			format:           "csv",
			queryParamString: "color=red",
		},
		{
			name:             "named strings csv",
			obj:              []testColor{"red", "blue"},
			format:           "csv",
			queryParamString: "color=red,blue",
		},
		{
			// Used to panic: the multi branch asserted obj.([]string).
			name:             "named strings multi",
			obj:              []testColor{"red", "blue"},
			format:           "multi",
			queryParamString: "color=red&color=blue",
		},
		{
			// TS 29.501 clause 5.3.13: arrays of JSON objects use the JSON syntax.
			name: "objects csv",
			obj: []models.PlmnId{
				{Mcc: "208", Mnc: "93"},
				{Mcc: "466", Mnc: "92"},
			},
			format:           "csv",
			queryParamString: "color=" + url.QueryEscape(`[{"mcc":"208","mnc":"93"},{"mcc":"466","mnc":"92"}]`),
		},
		{
			name:             "strings pipes",
			obj:              []string{"red", "blue", "yellow"},
			format:           "pipes",
			queryParamString: "color=" + url.QueryEscape("red|blue|yellow"),
		},
		{
			name:             "strings ssv",
			obj:              []string{"red", "blue", "yellow"},
			format:           "ssv",
			queryParamString: "color=" + url.QueryEscape("red blue yellow"),
		},
		{
			name:             "strings json",
			obj:              []string{"red", "blue", "yellow"},
			format:           "application/json",
			queryParamString: "color=" + url.QueryEscape(`["red","blue","yellow"]`),
		},
		{
			name: "obj json",
			obj: struct {
				Red    int `json:"red"`
				Blue   int `json:"blue"`
				Yellow int `json:"yellow"`
			}{
				Red:    255,
				Blue:   255,
				Yellow: 255,
			},
			format:           "application/json",
			queryParamString: "color=" + url.QueryEscape(`{"red":255,"blue":255,"yellow":255}`),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			queryParams := url.Values{}
			err := AddQueryParams(&queryParams, "color", tc.obj, tc.format)
			require.NoError(t, err)
			require.Equal(t, tc.queryParamString, encodeQuery(queryParams))
		})
	}
}

type testColor string

func TestPrepareRequestArrayQuery(t *testing.T) {
	queryParams := url.Values{}
	require.NoError(t, AddQueryParams(&queryParams, "appId", []string{"app1", "app2"}, "csv"))
	// A JSON query parameter keeps its commas escaped (TS 29.500 clause 5.2.10.2).
	require.NoError(t, AddQueryParams(&queryParams, "plmn-id",
		models.PlmnId{Mcc: "208", Mnc: "93"}, "application/json"))

	req, err := PrepareRequest(context.Background(), &clientTestConfiguration{},
		"http://udr.example/nudr-dr/v2/application-data/pfds", http.MethodGet, nil,
		map[string]string{}, queryParams, url.Values{}, "", "", nil)
	require.NoError(t, err)
	require.Equal(t,
		"appId=app1,app2&plmn-id="+url.QueryEscape(`{"mcc":"208","mnc":"93"}`),
		req.URL.RawQuery)
}

func TestMultipartDeserialize_LargerThanBuffer(t *testing.T) {
	reqJsonBody := `{
		"n1MessageContainer":{
			"n1MessageClass":"5GMM",
			"n1MessageContent":{
				"contentId":"n1Msg"
			}
		},
		"registrationCtxtContainer":{
			"ueContext":{
				"supi":"imsi-2089300007487",
				"pei":"imeisv-1110000000000000",
				"seafData":{
					"ngKsi":{
						"tsc":"NATIVE",
						"ksi":0
					},
					"keyAmf":{
						"keyType":"",
						"keyVal":"d04d0dfb241eee4e7fc070866ee9be5724e74a362efade8b6d3e84defd03195c"
					},
					"nh":"f6cdd59292429570efc9558a548f244a8bb542e75b4b48acc59080755432fa34",
					"ncc":1
				}
			},
			"anType":"3GPP_ACCESS",
			"anN2ApId":1,
			"ranNodeId":{
				"plmnId":{
					"mcc":"208",
					"mnc":"93"
				},
				"gNbId":{
					"bitLength":22,
					"gNBValue":"000001"
				}
			},
			"initialAmfName":"amf1",
			"userLocation":{
				"nrLocation":{
					"tai":{
						"plmnId":{
							"mcc":"208",
							"mnc":"93"
						},
						"tac":"000001"
					},
					"ncgi":{
						"plmnId":{
							"mcc":"208",
							"mnc":"93"
						},
						"nrCellId":"000004001"
					},
					"ueLocationTimestamp":"2024-04-12T09:54:54.152026945Z"
				}
			},
			"rrcEstCause":"2",
			"anN2IPv4Addr":"172.16.21.2:39249",
			"allowedNssai":{
				"allowedSnssaiList":[
					{
						"allowedSnssai":{
							"sst":1,
							"sd":"111111"
						},
						"nsiInformationList":[
							{
								"nrfId":"http://10.100.200.10:8000/nnrf-nfm/v1/nf-instances",
								"nsiId":"2"
							}
						]
					}
				],
				"accessType":"3GPP_ACCESS"
			}
		}
	}`
	reqBody := "--D4/?XquckV=bx9{dC}EG[TUQEzEb.'(CG(k8,B:D++6w3M5qJ?P]B]-Xk" +
		"\r\n" +
		"Content-Type: application/json" +
		"\r\n\r\n" +
		reqJsonBody +
		"\r\n" +
		"--D4/?XquckV=bx9{dC}EG[TUQEzEb.'(CG(k8,B:D++6w3M5qJ?P]B]-Xk--" +
		"\r\n"
	fmt.Println(reqBody)
	notify := models.N1MessageNotifyRequestBody{}
	boundary := "D4/?XquckV=bx9{dC}EG[TUQEzEb.'(CG(k8,B:D++6w3M5qJ?P]B]-Xk"
	err := multipart.Unmarshal(boundary, []byte(reqBody), &notify)
	require.NoError(t, err)
	require.NotNil(t, notify.JsonData)
	require.NotNil(t, notify.JsonData.RegistrationCtxtContainer)
	require.NotNil(t, notify.JsonData.N1MessageContainer)
}

func TestCallAPIPreservesDefaultRedirectBehaviorWithoutPolicy(t *testing.T) {
	tests := []struct {
		name      string
		newConfig func(*http.Client) Configuration
	}{
		{
			name: "provider absent",
			newConfig: func(client *http.Client) Configuration {
				return &clientTestConfiguration{httpClient: client}
			},
		},
		{
			name: "nil policy",
			newConfig: func(client *http.Client) Configuration {
				return &redirectClientTestConfiguration{
					clientTestConfiguration: &clientTestConfiguration{httpClient: client},
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			client := &http.Client{
				Transport: clientTestRoundTripper(func(request *http.Request) (*http.Response, error) {
					requests.Add(1)
					if request.URL.Host == "origin.example.com" {
						return clientTestResponse(request, http.StatusTemporaryRedirect, http.Header{
							"Location": {"https://target.example.com/resource"},
						}), nil
					}
					return clientTestResponse(request, http.StatusNoContent, nil), nil
				}),
			}
			request, err := http.NewRequest(http.MethodGet, "https://origin.example.com/resource", nil)
			require.NoError(t, err)

			response, err := CallAPI(test.newConfig(client), request)

			require.NoError(t, err)
			require.Equal(t, http.StatusNoContent, response.StatusCode)
			require.NoError(t, response.Body.Close())
			require.Equal(t, int32(2), requests.Load())
			require.Nil(t, client.CheckRedirect)
		})
	}
}

func TestCallAPIPreservesExistingRedirectPolicyWithoutNewPolicy(t *testing.T) {
	tests := []struct {
		name      string
		newConfig func(*http.Client) Configuration
	}{
		{
			name: "provider absent",
			newConfig: func(client *http.Client) Configuration {
				return &clientTestConfiguration{httpClient: client}
			},
		},
		{
			name: "nil policy",
			newConfig: func(client *http.Client) Configuration {
				return &redirectClientTestConfiguration{
					clientTestConfiguration: &clientTestConfiguration{httpClient: client},
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var redirectCalls atomic.Int32
			var targetRequests atomic.Int32
			existingPolicy := func(_ *http.Request, _ []*http.Request) error {
				redirectCalls.Add(1)
				return http.ErrUseLastResponse
			}
			client := &http.Client{
				Transport: clientTestRoundTripper(func(request *http.Request) (*http.Response, error) {
					if request.URL.Host == "target.example.com" {
						targetRequests.Add(1)
						return clientTestResponse(request, http.StatusNoContent, nil), nil
					}
					return clientTestResponse(request, http.StatusTemporaryRedirect, http.Header{
						"Location": {"https://target.example.com/resource"},
					}), nil
				}),
				CheckRedirect: existingPolicy,
			}
			configuration := test.newConfig(client)
			request, err := http.NewRequest(http.MethodGet, "https://origin.example.com/resource", nil)
			require.NoError(t, err)

			selected, err := selectHTTPClient(configuration, request)
			require.NoError(t, err)
			require.Same(t, client, selected)

			response, err := CallAPI(configuration, request)
			require.NoError(t, err)
			require.Equal(t, http.StatusTemporaryRedirect, response.StatusCode)
			require.NoError(t, response.Body.Close())
			require.Equal(t, int32(1), redirectCalls.Load())
			require.Zero(t, targetRequests.Load())
			require.NotNil(t, client.CheckRedirect)
		})
	}
}

func TestSelectHTTPClientPreservesSelectedClient(t *testing.T) {
	t.Run("explicit client takes precedence", func(t *testing.T) {
		transport := &clientTestTransport{marker: "unchanged"}
		jar, err := cookiejar.New(nil)
		require.NoError(t, err)
		originalRedirectError := errors.New("original redirect policy")
		originalRedirectPolicy := func(_ *http.Request, _ []*http.Request) error {
			return originalRedirectError
		}
		original := &http.Client{
			Transport:     transport,
			CheckRedirect: originalRedirectPolicy,
			Jar:           jar,
			Timeout:       23 * time.Second,
		}
		configuration := &redirectClientTestConfiguration{
			clientTestConfiguration: &clientTestConfiguration{httpClient: original},
			policy:                  RejectRedirects,
		}
		request, err := http.NewRequest(http.MethodGet, "custom://origin.example.com/resource", nil)
		require.NoError(t, err)

		selected, err := selectHTTPClient(configuration, request)

		require.NoError(t, err)
		require.NotSame(t, original, selected)
		requireSameHTTPClientSettings(t, original, selected)
		require.ErrorIs(t, selected.CheckRedirect(nil, nil), http.ErrUseLastResponse)
		require.ErrorIs(t, original.CheckRedirect(nil, nil), originalRedirectError)
		require.Equal(t, "unchanged", transport.marker)
	})

	for _, test := range []struct {
		name     string
		scheme   string
		original *http.Client
	}{
		{name: "shared HTTPS client", scheme: "https", original: innerHTTP2Client},
		{name: "shared cleartext client", scheme: "http", original: innerHTTP2CleartextClient},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.Nil(t, test.original.CheckRedirect)
			configuration := &redirectClientTestConfiguration{
				clientTestConfiguration: &clientTestConfiguration{},
				policy:                  RejectRedirects,
			}
			request, err := http.NewRequest(http.MethodGet, test.scheme+"://origin.example.com/resource", nil)
			require.NoError(t, err)

			selected, err := selectHTTPClient(configuration, request)

			require.NoError(t, err)
			require.NotSame(t, test.original, selected)
			requireSameHTTPClientSettings(t, test.original, selected)
			require.ErrorIs(t, selected.CheckRedirect(nil, nil), http.ErrUseLastResponse)
			require.Nil(t, test.original.CheckRedirect)
		})
	}
}

func TestCallAPIRedirectPolicyPreservesMetrics(t *testing.T) {
	for _, redirectStatus := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(fmt.Sprintf("status_%d", redirectStatus), func(t *testing.T) {
			var metricCalls atomic.Int32
			var metricStatus atomic.Int32
			var metricMethod string
			var metricService string
			client := &http.Client{
				Transport: clientTestRoundTripper(func(request *http.Request) (*http.Response, error) {
					return clientTestResponse(request, redirectStatus, http.Header{
						"Location": {"https://target.example.com/resource"},
					}), nil
				}),
			}
			configuration := &redirectClientTestConfiguration{
				clientTestConfiguration: &clientTestConfiguration{
					httpClient: client,
					metrics: func(method string, service string, status int, duration float64) {
						metricCalls.Add(1)
						metricStatus.Store(int32(status))
						metricMethod = method
						metricService = service
						require.GreaterOrEqual(t, duration, float64(0))
					},
				},
				policy: RejectRedirects,
			}
			request, err := http.NewRequest(http.MethodPost, "https://origin.example.com/nupf-ee/v1/resource", nil)
			require.NoError(t, err)

			response, err := CallAPI(configuration, request)

			require.NoError(t, err)
			require.Equal(t, redirectStatus, response.StatusCode)
			require.NoError(t, response.Body.Close())
			require.Equal(t, int32(1), metricCalls.Load())
			require.Equal(t, int32(redirectStatus), metricStatus.Load())
			require.Equal(t, http.MethodPost, metricMethod)
			require.Equal(t, "nupf-ee", metricService)
			require.Nil(t, client.CheckRedirect)
		})
	}
}

func TestCallAPIRedirectPolicyConcurrentUse(t *testing.T) {
	transport := clientTestRoundTripper(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "origin.example.com" {
			return clientTestResponse(request, http.StatusTemporaryRedirect, http.Header{
				"Location": {"https://target.example.com/resource"},
			}), nil
		}
		return clientTestResponse(request, http.StatusNoContent, nil), nil
	})
	followClient := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}
	var existingPolicyCalls atomic.Int32
	existingPolicyClient := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			existingPolicyCalls.Add(1)
			return http.ErrUseLastResponse
		},
	}
	followConfiguration := &clientTestConfiguration{httpClient: followClient}
	existingPolicyConfiguration := &clientTestConfiguration{httpClient: existingPolicyClient}
	rejectConfiguration := &redirectClientTestConfiguration{
		clientTestConfiguration: &clientTestConfiguration{httpClient: existingPolicyClient},
		policy:                  RejectRedirects,
	}

	const iterations = 50
	errorsCh := make(chan error, iterations*3)
	var waitGroup sync.WaitGroup
	for range iterations {
		waitGroup.Add(3)
		go func() {
			defer waitGroup.Done()
			errorsCh <- callAPIExpectStatus(followConfiguration, http.StatusNoContent)
		}()
		go func() {
			defer waitGroup.Done()
			errorsCh <- callAPIExpectStatus(existingPolicyConfiguration, http.StatusTemporaryRedirect)
		}()
		go func() {
			defer waitGroup.Done()
			errorsCh <- callAPIExpectStatus(rejectConfiguration, http.StatusTemporaryRedirect)
		}()
	}
	waitGroup.Wait()
	close(errorsCh)

	for err := range errorsCh {
		require.NoError(t, err)
	}
	require.Nil(t, followClient.CheckRedirect)
	require.NotNil(t, existingPolicyClient.CheckRedirect)
	require.Equal(t, int32(iterations), existingPolicyCalls.Load())
}

func TestSelectHTTPClientRedirectPolicyConcurrentSharedUse(t *testing.T) {
	followConfiguration := &clientTestConfiguration{}
	rejectConfiguration := &redirectClientTestConfiguration{
		clientTestConfiguration: &clientTestConfiguration{},
		policy:                  RejectRedirects,
	}
	request, err := http.NewRequest(http.MethodGet, "https://origin.example.com/resource", nil)
	require.NoError(t, err)

	const iterations = 100
	errorsCh := make(chan error, iterations*2)
	var waitGroup sync.WaitGroup
	for range iterations {
		waitGroup.Add(2)
		go func() {
			defer waitGroup.Done()
			selected, selectErr := selectHTTPClient(followConfiguration, request)
			if selectErr != nil {
				errorsCh <- selectErr
				return
			}
			if selected != innerHTTP2Client || selected.CheckRedirect != nil {
				errorsCh <- errors.New("follow selection changed shared HTTPS client")
				return
			}
			errorsCh <- nil
		}()
		go func() {
			defer waitGroup.Done()
			selected, selectErr := selectHTTPClient(rejectConfiguration, request)
			if selectErr != nil {
				errorsCh <- selectErr
				return
			}
			if selected == innerHTTP2Client {
				errorsCh <- errors.New("reject selection returned shared HTTPS client")
				return
			}
			if !errors.Is(selected.CheckRedirect(nil, nil), http.ErrUseLastResponse) {
				errorsCh <- errors.New("reject selection did not install redirect policy")
				return
			}
			errorsCh <- nil
		}()
	}
	waitGroup.Wait()
	close(errorsCh)

	for err := range errorsCh {
		require.NoError(t, err)
	}
	require.Nil(t, innerHTTP2Client.CheckRedirect)
}

func callAPIExpectStatus(configuration Configuration, expectedStatus int) error {
	request, err := http.NewRequest(http.MethodGet, "https://origin.example.com/resource", nil)
	if err != nil {
		return err
	}
	response, err := CallAPI(configuration, request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != expectedStatus {
		return fmt.Errorf("status = %d, want %d", response.StatusCode, expectedStatus)
	}
	return nil
}

func clientTestResponse(request *http.Request, status int, header http.Header) *http.Response {
	if header == nil {
		header = make(http.Header)
	}
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader("")),
		Request:    request,
	}
}

func requireSameHTTPClientSettings(t *testing.T, expected *http.Client, actual *http.Client) {
	t.Helper()
	require.Same(t, expected.Transport, actual.Transport)
	require.Equal(t, expected.Timeout, actual.Timeout)
	if expected.Jar == nil {
		require.Nil(t, actual.Jar)
	} else {
		require.Same(t, expected.Jar, actual.Jar)
	}
}

func TestConfigureHTTP2Clients(t *testing.T) {
	oldRead, oldPing, oldVerify := defaultReadIdleTimeout, defaultPingTimeout, defaultTLSVerify
	t.Cleanup(func() { require.NoError(t, ConfigureHTTP2Clients(oldRead, oldPing, oldVerify)) })
	oldInner := GetInnerHTTP2CleartextClient()
	oldNfm := GetNfmHTTP2CleartextClient()
	oldSecure := NewNfmHttp2Client(true)
	require.NoError(t, ConfigureHTTP2Clients(30*time.Second, 5*time.Second))
	for _, scheme := range []string{"http", "https"} {
		request, err := http.NewRequest(http.MethodGet, scheme+"://example.com", nil)
		require.NoError(t, err)
		client, err := selectHTTPClient(&clientTestConfiguration{}, request)
		require.NoError(t, err)
		require.Equal(t, ClientTimeout, client.Timeout)
		require.IsType(t, &otelhttp.Transport{}, client.Transport)
		nfm := NewNfmHttp2Client(scheme == "https")
		require.Equal(t, NfmClientTimeout, nfm.Timeout)
		require.IsType(t, &otelhttp.Transport{}, nfm.Transport)
		custom := &http.Client{Timeout: 7 * time.Second}
		selected, err := selectHTTPClient(&clientTestConfiguration{httpClient: custom}, request)
		require.NoError(t, err)
		require.Same(t, custom, selected)
	}
	require.NotSame(t, oldInner, GetInnerHTTP2CleartextClient())
	require.NotSame(t, oldNfm, GetNfmHTTP2CleartextClient())
	require.NotSame(t, oldSecure, NewNfmHttp2Client(true))
	current := NewNfmHttp2Client(true)
	require.NoError(t, ConfigureHTTP2Clients(30*time.Second, 5*time.Second, false))
	require.Same(t, current, NewNfmHttp2Client(true))
	for _, invalid := range [][2]time.Duration{{-1, time.Second}, {time.Second, -1}} {
		require.Error(t, ConfigureHTTP2Clients(invalid[0], invalid[1], false))
		require.Same(t, current, NewNfmHttp2Client(true))
	}
	require.Error(t, ConfigureHTTP2Clients(0, 0, true, false))
	require.Same(t, current, NewNfmHttp2Client(true))
	require.Equal(t, 30*time.Second, defaultReadIdleTimeout)
	require.Equal(t, 5*time.Second, defaultPingTimeout)
	require.False(t, defaultTLSVerify)
	require.NoError(t, ConfigureHTTP2Clients(0, 0, false))
}

func TestSBIConfiguredTLSVerification(t *testing.T) {
	oldRead, oldPing, oldVerify := defaultReadIdleTimeout, defaultPingTimeout, defaultTLSVerify
	t.Cleanup(func() { _ = ConfigureHTTP2Clients(oldRead, oldPing, oldVerify) })
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	secure := tlsServer.NewUnstartedServer(handler)
	secure.EnableHTTP2 = true
	secure.Config.ErrorLog = tlsLog.New(io.Discard, "", 0)
	secure.StartTLS()
	defer secure.Close()
	cleartext := tlsServer.NewUnstartedServer(handler)
	cleartext.Config.Protocols = new(http.Protocols)
	cleartext.Config.Protocols.SetHTTP1(true)
	cleartext.Config.Protocols.SetUnencryptedHTTP2(true)
	cleartext.Start()
	defer cleartext.Close()
	// Omitting verify after enabling it must restore false, even with unchanged timeouts.
	for _, options := range [][]bool{{false}, {true}, nil, {false}} {
		verify := len(options) == 1 && options[0]
		require.NoError(t, ConfigureHTTP2Clients(oldRead, oldPing, options...))
		for _, url := range []string{secure.URL, cleartext.URL} {
			https := strings.HasPrefix(url, "https:")
			req, err := http.NewRequest(http.MethodGet, url, nil)
			require.NoError(t, err)
			selected, err := selectHTTPClient(&clientTestConfiguration{}, req)
			require.NoError(t, err)
			for _, client := range []*http.Client{selected, NewNfmHttp2Client(https), NewHttp2Client(https, verify, ClientTimeout, oldRead, oldPing)} {
				resp, err := client.Get(url)
				if resp != nil {
					require.NoError(t, resp.Body.Close())
				}
				if https && verify {
					var unknown tlsX509.UnknownAuthorityError
					require.ErrorAs(t, err, &unknown)
				} else {
					require.NoError(t, err)
					require.Equal(t, http.StatusNoContent, resp.StatusCode)
					require.Equal(t, 2, resp.ProtoMajor)
				}
			}
		}
	}
}
