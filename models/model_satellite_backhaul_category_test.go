package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSatelliteBackhaulCategoryDynamicWireValues(t *testing.T) {
	for want, got := range map[string]SatelliteBackhaulCategory{
		"DYNAMIC_GEO":       SatelliteBackhaulCategory_DYNAMIC_GEO,
		"DYNAMIC_MEO":       SatelliteBackhaulCategory_DYNAMIC_MEO,
		"DYNAMIC_LEO":       SatelliteBackhaulCategory_DYNAMIC_LEO,
		"DYNAMIC_OTHER_SAT": SatelliteBackhaulCategory_DYNAMIC_OTHER_SAT,
	} {
		b, err := json.Marshal(got)
		require.NoError(t, err)
		require.Equal(t, `"`+want+`"`, string(b))
	}
}

func TestSatelliteFieldsJSONRoundTrip(t *testing.T) {
	create := Smf_PDUSess_SmContextCreateData{
		SatelliteBackhaulCat: SatelliteBackhaulCategory_DYNAMIC_LEO,
		GeoSatelliteId:       "geo-1",
		ServingSatelliteId:   "sat-7",
	}
	update := Smf_PDUSess_SmContextUpdateData{
		SatelliteBackhaulCat: SatelliteBackhaulCategory_GEO,
		GeoSatelliteId:       "geo-2",
		ServingSatelliteId:   "sat-8",
	}
	for name, v := range map[string]any{"create": create, "update": update} {
		b, err := json.Marshal(v)
		require.NoError(t, err, name)
		require.Contains(t, string(b), `"geoSatelliteId"`, name)
		require.Contains(t, string(b), `"servingSatelliteId"`, name)
	}

	var gotCreate Smf_PDUSess_SmContextCreateData
	b, _ := json.Marshal(create)
	require.NoError(t, json.Unmarshal(b, &gotCreate))
	require.Equal(t, create.GeoSatelliteId, gotCreate.GeoSatelliteId)
	require.Equal(t, create.ServingSatelliteId, gotCreate.ServingSatelliteId)
	require.Equal(t, create.SatelliteBackhaulCat, gotCreate.SatelliteBackhaulCat)

	b, err := json.Marshal(Smf_PDUSess_SmContextCreateData{})
	require.NoError(t, err)
	require.NotContains(t, string(b), "SatelliteId")
}

func TestUePolCtrlSatBackhaulCategoryJSONRoundTrip(t *testing.T) {
	for name, v := range map[string]any{
		"request": Pcf_UEPolCtrl_PolicyAssociationRequest{SatBackhaulCategory: SatelliteBackhaulCategory_GEO},
		"update":  Pcf_UEPolCtrl_PolicyAssociationUpdateRequest{SatBackhaulCategory: SatelliteBackhaulCategory_GEO},
		"valrep":  Pcf_UEPolCtrl_UeRequestedValueRep{SatBackhaulCategory: SatelliteBackhaulCategory_GEO},
	} {
		b, err := json.Marshal(v)
		require.NoError(t, err, name)
		require.Contains(t, string(b), `"satBackhaulCategory":"GEO"`, name)
	}
}

func TestUePolCtrlRequestTriggerSatCategoryChg(t *testing.T) {
	b, err := json.Marshal(Pcf_UEPolCtrl_RequestTrigger_SAT_CATEGORY_CHG)
	require.NoError(t, err)
	require.Equal(t, `"SAT_CATEGORY_CHG"`, string(b))
}
