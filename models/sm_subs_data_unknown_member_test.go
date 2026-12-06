package models

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// SM subscription data as a UDM sends it to the SMF (TS 29.503 SmSubsData: an array of
// SessionManagementSubscriptionData). A UDM of a later release, or with vendor extensions, adds
// members this version does not know; TS 29.500 clause 6.6.2 says that they shall be ignored.
const smSubsData = `[{"singleNssai":{"sst":1,"sd":"010203"},` +
	`"dnnConfigurations":{"internet":{"pduSessionTypes":{"defaultSessionType":"IPV4","allowedSessionTypes":["IPV4"]},` +
	`"sscModes":{"defaultSscMode":"SSC_MODE_1","allowedSscModes":["SSC_MODE_1"]}NESTED}}EXTRA}]`

func smSubsDataWith(extra, nested string) string {
	return strings.NewReplacer("EXTRA", extra, "NESTED", nested).Replace(smSubsData)
}

func requireOneInternetDnn(t *testing.T, body string) {
	t.Helper()
	var d Udm_SDM_SmSubsData
	require.NoError(t, json.Unmarshal([]byte(body), &d))
	require.Len(t, d.IndividualSmSubsData, 1)
	require.Contains(t, d.IndividualSmSubsData[0].DnnConfigurations, "internet")
}

// Control: no unknown member.
func TestSmSubsDataControl(t *testing.T) {
	requireOneInternetDnn(t, smSubsDataWith("", ""))
}

// chfGroupId is a Rel-19 member of SessionManagementSubscriptionData (TS 29.503 V19.7.0).
func TestSmSubsDataRel19Member(t *testing.T) {
	requireOneInternetDnn(t, smSubsDataWith(`,"chfGroupId":"chfgroup-1"`, ""))
}

func TestSmSubsDataVendorMember(t *testing.T) {
	requireOneInternetDnn(t, smSubsDataWith(`,"vendorSpecific-000001":{"x":1}`, ""))
}

func TestSmSubsDataNestedUnknownMember(t *testing.T) {
	requireOneInternetDnn(t, smSubsDataWith("", `,"futureDnnParameter":true`))
}
