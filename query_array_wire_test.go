package openapi_test

// Wire tests for array query parameters (TS 29.501 clause 5.3.13). They only use APIs that
// exist in openapi main (e05c000), feat/r19 (fa13ceb) and the fixed tree, so the same file
// shows how each version puts an array on the wire.

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/free5gc/openapi"
	"github.com/free5gc/openapi/models"
	"github.com/free5gc/openapi/nef/PFDMgmt"
	"github.com/free5gc/openapi/udr/DR"
)

// recordQuery starts an h2c server (the generated clients speak HTTP/2 cleartext) that
// stores the raw query of each request and answers 200 with an empty JSON array.
func recordQuery(t *testing.T, raw *string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		*raw = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "[]")
	}), &http2.Server{}))
	t.Cleanup(srv.Close)
	return srv
}

func TestWireReadPFDDataAppIds(t *testing.T) {
	cases := []struct {
		name   string
		appIds []string
		want   string
	}{
		{"one app (control)", []string{"app1"}, "appId=app1"},
		{"two apps", []string{"app1", "app2"}, "appId=app1,app2"},
		{"comma inside a value", []string{"a,b", "c"}, "appId=a%2Cb,c"},
		{"space inside a value", []string{"a b", "c"}, "appId=a+b,c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var raw string
			srv := recordQuery(t, &raw)
			cfg := DR.NewConfiguration()
			cfg.SetBasePath(srv.URL)
			_, err := DR.NewAPIClient(cfg).PFDDataStoreApi.ReadPFDData(context.Background(),
				&DR.ReadPFDDataRequest{AppId: tc.appIds})
			if err != nil {
				t.Fatalf("ReadPFDData: %v", err)
			}
			t.Logf("WIRE ReadPFDData %q -> %s", tc.appIds, raw)
			if raw != tc.want {
				t.Errorf("query = %s, want %s", raw, tc.want)
			}
		})
	}
}

func TestWireNnefPFDAllFetchApplicationIds(t *testing.T) {
	var raw string
	srv := recordQuery(t, &raw)
	cfg := PFDMgmt.NewConfiguration()
	cfg.SetBasePath(srv.URL)
	_, err := PFDMgmt.NewAPIClient(cfg).PFDOfApplicationsApi.NnefPFDmanagementAllFetch(context.Background(),
		&PFDMgmt.NnefPFDmanagementAllFetchRequest{ApplicationIds: []string{"app1", "app2"}})
	if err != nil {
		t.Fatalf("NnefPFDmanagementAllFetch: %v", err)
	}
	t.Logf("WIRE NnefPFDmanagementAllFetch [app1 app2] -> %s", raw)
	if want := "application-ids=app1,app2"; raw != want {
		t.Errorf("query = %s, want %s", raw, want)
	}
}

// prepare builds the request the generated clients would send and returns its raw query.
func prepare(t *testing.T, q url.Values) string {
	t.Helper()
	req, err := openapi.PrepareRequest(context.Background(), DR.NewConfiguration(),
		"http://udr.example/nudr-dr/v2/application-data/pfds", http.MethodGet, nil,
		map[string]string{}, q, url.Values{}, "", "", nil)
	if err != nil {
		t.Fatalf("PrepareRequest: %v", err)
	}
	return req.URL.RawQuery
}

// add calls AddQueryParams and turns a panic into a test failure.
func add(t *testing.T, q url.Values, name string, obj any, format string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AddQueryParams(%s, %T, %s) panicked: %v", name, obj, format, r)
		}
	}()
	if err := openapi.AddQueryParams(&q, name, obj, format); err != nil {
		t.Fatalf("AddQueryParams: %v", err)
	}
}

// udr/imsDR GetProfileData sends dataset-names, a []Hss_imsSDM_DataSetName, as "multi".
func TestAddQueryParamsNamedStringMulti(t *testing.T) {
	q := url.Values{}
	add(t, q, "dataset-names", []models.Hss_imsSDM_DataSetName{"IFC_DATA", "TRACE_DATA"}, "multi")
	got := prepare(t, q)
	t.Logf("WIRE dataset-names multi -> %s", got)
	if want := "dataset-names=IFC_DATA&dataset-names=TRACE_DATA"; got != want {
		t.Errorf("query = %s, want %s", got, want)
	}
}

// udr/DR QueryAmData sends adjacent-plmns, a []PlmnId, as "csv"; TS 29.501 clause 5.3.13
// formats arrays of JSON objects with the JSON syntax.
func TestAddQueryParamsObjectArrayCsv(t *testing.T) {
	q := url.Values{}
	add(t, q, "adjacent-plmns", []models.PlmnId{{Mcc: "208", Mnc: "93"}, {Mcc: "466", Mnc: "92"}}, "csv")
	got := prepare(t, q)
	t.Logf("WIRE adjacent-plmns csv -> %s", got)
	if want := "adjacent-plmns=" + url.QueryEscape(`[{"mcc":"208","mnc":"93"},{"mcc":"466","mnc":"92"}]`); got != want {
		t.Errorf("query = %s, want %s", got, want)
	}
}

// Control: the commas of a JSON query parameter stay percent-encoded in every version
// (TS 29.500 clause 5.2.10.2).
func TestJSONQueryParamCommaEscaped(t *testing.T) {
	q := url.Values{}
	add(t, q, "plmn-id", models.PlmnId{Mcc: "208", Mnc: "93"}, "application/json")
	got := prepare(t, q)
	t.Logf("WIRE plmn-id json -> %s", got)
	if want := "plmn-id=" + url.QueryEscape(`{"mcc":"208","mnc":"93"}`); got != want {
		t.Errorf("query = %s, want %s", got, want)
	}
}
