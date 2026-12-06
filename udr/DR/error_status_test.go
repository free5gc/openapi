package DR

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/free5gc/openapi"
)

// An error response keeps its HTTP status in the GenericOpenAPIError, whatever its body: TS 29.500
// clause 5.2.7.2 (NOTE 5) allows a 404 without ProblemDetails, and a router or proxy can answer
// with text/plain or text/html. The UDM, for example, relays the status of QueryAuthSubsData.
func TestQueryAuthSubsDataErrorStatus(t *testing.T) {
	cases := []struct {
		name, contentType, body string
		status                  int
	}{
		{"404-empty", "", "", http.StatusNotFound},
		{"404-text", "text/plain; charset=utf-8", "404 page not found", http.StatusNotFound},
		{"503-html", "text/html", "<html><body>Service Unavailable</body></html>", http.StatusServiceUnavailable},
		{"404-problem-control", "application/problem+json", `{"status":404,"cause":"USER_NOT_FOUND"}`, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}), &http2.Server{}))
			defer srv.Close()

			cfg := NewConfiguration()
			cfg.SetBasePath(srv.URL)
			ueID := "imsi-208930000000001"
			_, err := NewAPIClient(cfg).AuthenticationDataDocumentApi.QueryAuthSubsData(
				context.Background(), &QueryAuthSubsDataRequest{UeId: &ueID})
			var apiErr openapi.GenericOpenAPIError
			require.True(t, errors.As(err, &apiErr), "error %T %v is not a GenericOpenAPIError", err, err)
			require.Equal(t, tc.status, apiErr.ErrorStatus)
			require.Equal(t, tc.body, string(apiErr.RawBody))
		})
	}
}
