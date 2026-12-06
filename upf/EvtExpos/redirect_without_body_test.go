package EvtExpos

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/free5gc/openapi"
	"github.com/free5gc/openapi/models"
)

// A client that does not follow redirects gets the 307/308 itself; the SMF, for example, sets
// openapi.RejectRedirects on its UPF event exposure client. A redirect usually comes without a
// body: the client keeps the status and the Location (TS 29.500 clause 6.10.9.1) instead of
// failing on the empty body. The Location points to a server of the test, so that nothing has to
// be resolved even if the redirect were followed.
func TestCreateSubscriptionRedirectWithoutBody(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
			}))
			defer target.Close()
			location := target.URL + "/nupf-ee/v1/ee-subscriptions"
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Location", location)
				w.WriteHeader(status)
			}))
			defer origin.Close()

			cfg := NewConfiguration()
			cfg.SetBasePath(origin.URL)
			cfg.SetHTTPClient(&http.Client{})
			cfg.SetRedirectPolicy(openapi.RejectRedirects)
			request := &CreateSubscriptionRequest{}
			request.SetRequestBody(models.Upf_EvtExpos_CreateEventSubscription{
				Subscription: &models.Upf_EvtExpos_UpfEventSubscription{
					EventNotifyUri:      "https://consumer.example.com/notify",
					NotifyCorrelationId: "correlation-id",
				},
			})
			_, err := NewAPIClient(cfg).SubscriptionsCollectionApi.CreateSubscription(context.Background(), request)

			var apiErr openapi.GenericOpenAPIError
			require.True(t, errors.As(err, &apiErr), "error %T %v is not a GenericOpenAPIError", err, err)
			require.Equal(t, status, apiErr.ErrorStatus)
			model, ok := apiErr.Model().(CreateSubscriptionError)
			require.True(t, ok, "model %T", apiErr.Model())
			require.Equal(t, location, model.Location)
		})
	}
}
