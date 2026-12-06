package openapi

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/free5gc/openapi/models"
)

func TestUndecodableErrorBody(t *testing.T) {
	pd := new(models.ProblemDetails)
	UndecodableErrorBody(pd, http.StatusNotFound)
	require.Equal(t, int32(http.StatusNotFound), pd.Status)

	// A status the body did carry is kept.
	pd = &models.ProblemDetails{Status: http.StatusBadRequest}
	UndecodableErrorBody(pd, http.StatusNotFound)
	require.Equal(t, int32(http.StatusBadRequest), pd.Status)

	// Targets without a Status field, and nil, are left alone.
	rr := new(models.RedirectResponse)
	UndecodableErrorBody(rr, http.StatusTemporaryRedirect)
	require.Equal(t, models.RedirectResponse{}, *rr)
	var reports []models.Nef_T8PFDMgmt_PfdReport
	UndecodableErrorBody(&reports, http.StatusInternalServerError)
	require.Nil(t, reports)
	UndecodableErrorBody(nil, http.StatusNotFound)
	UndecodableErrorBody((*models.ProblemDetails)(nil), http.StatusNotFound)
}
