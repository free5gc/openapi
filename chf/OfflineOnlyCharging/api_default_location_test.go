package OfflineOnlyCharging

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/free5gc/openapi/models"
)

// TS 32.291 6.1.3.2.3.1 / TS 29.501 4.6.1.1.1.2: the 201 of the POST that creates a
// charging data resource carries the URI of that resource only in the Location header,
// and the consumer needs it for every later update and release. The TS 32.291 yaml
// does not declare the header; hack/oss-overlay adds it. The field is read through
// reflection so that this test also compiles, and fails, on a tree generated without
// that overlay step.
func TestOfflinechargingdataPostReturnsLocation(t *testing.T) {
	const location = "http://chf.example/nchf-offlineonlycharging/v1/offlinechargingdata/ref-0001"
	srv := httptest.NewServer(h2c.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Location", location)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"invocationSequenceNumber":0}`)
	}), &http2.Server{}))
	defer srv.Close()

	cfg := NewConfiguration()
	cfg.SetBasePath(srv.URL)
	rsp, err := NewAPIClient(cfg).DefaultApi.OfflinechargingdataPost(context.Background(),
		&OfflinechargingdataPostRequest{RequestBody: &models.Chf_OfflineOnlyCharging_ChargingDataRequest{}})
	if err != nil {
		t.Fatalf("OfflinechargingdataPost: %v", err)
	}
	field := reflect.ValueOf(rsp).Elem().FieldByName("Location")
	if !field.IsValid() {
		t.Fatal("OfflinechargingdataPostResponse has no Location field: the 201 Location header is dropped")
	}
	if got := field.String(); got != location {
		t.Fatalf("Location = %q, want %q", got, location)
	}
}
