package SDM

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

// GetSmData is what the SMF calls during PDU session establishment: the SM subscription data must
// decode when the UDM adds members this version does not know (TS 29.500 clause 6.6.2).
func TestGetSmDataUnknownMembers(t *testing.T) {
	cases := map[string]string{
		"control":       ``,
		"rel19-member":  `,"chfGroupId":"chfgroup-1"`,
		"vendor-member": `,"vendorSpecific-000001":{"x":1}`,
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			body := `[{"singleNssai":{"sst":1,"sd":"010203"},"dnnConfigurations":{"internet":` +
				`{"pduSessionTypes":{"defaultSessionType":"IPV4"},"sscModes":{"defaultSscMode":"SSC_MODE_1"}}}` +
				extra + `}]`
			srv := httptest.NewServer(h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}), &http2.Server{}))
			defer srv.Close()

			cfg := NewConfiguration()
			cfg.SetBasePath(srv.URL)
			supi := "imsi-208930000000001"
			rsp, err := NewAPIClient(cfg).SessionManagementSubscriptionDataRetrievalApi.GetSmData(
				context.Background(), &GetSmDataRequest{Supi: &supi})
			require.NoError(t, err)
			require.NotNil(t, rsp.Udm_SDM_SmSubsData)
			require.Len(t, rsp.Udm_SDM_SmSubsData.IndividualSmSubsData, 1)
		})
	}
}
