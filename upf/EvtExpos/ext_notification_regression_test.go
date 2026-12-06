package EvtExpos

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/free5gc/openapi/models"
)

// TS 29.564 ExtNotificationData: one NotificationData is sent as an object, 2..N as an array.
// The receiver below decodes like the SMF in go-upf tests/contracts/nupf: one object.
func TestShapeEeNotificationBody(t *testing.T) {
	cases := []struct {
		name      string
		n         int
		wantFirst byte
	}{
		{"S28_single_notification_is_an_object", 1, '{'},
		{"C07_two_notifications_are_an_array", 2, '['},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var body []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ = io.ReadAll(r.Body)
				if c.n == 1 {
					var one models.Upf_EvtExpos_NotificationData
					if err := json.Unmarshal(body, &one); err != nil {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer srv.Close()
			configuration := NewConfiguration()
			configuration.SetHTTPClient(&http.Client{})
			client := NewAPIClient(configuration)
			items := make([]models.Upf_EvtExpos_NotificationData, c.n)
			for i := range items {
				items[i] = models.Upf_EvtExpos_NotificationData{
					CorrelationId:     "smf-correlation",
					NotificationItems: []models.Upf_EvtExpos_NotificationItem{{EventType: models.Upf_EvtExpos_EventType_USER_DATA_USAGE_MEASURES}},
				}
			}
			_, err := client.SubscriptionsCollectionApi.CreateSubscriptionEeNotification(context.Background(),
				srv.URL+"/notify", &CreateSubscriptionEeNotificationRequest{RequestBody: items})
			if len(body) == 0 || body[0] != c.wantFirst {
				t.Fatalf("body %s, want it to start with %q", body, c.wantFirst)
			}
			if err != nil {
				t.Fatalf("notification rejected: %v", err)
			}
		})
	}
}
