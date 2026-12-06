package models

// JSON shape regression tests for types that exist in both the Rel-17 (main) and the Rel-19
// models. They decode a body a 3GPP peer may send, encode it again and check the result.

import (
	"encoding/json"
	"strings"
	"testing"
)

type shapeCase struct {
	name  string
	value func() any // a pointer to a zero value of the type under test
	in    string
	want  []string // substrings the re-encoded JSON must contain
	avoid []string // substrings it must not contain
}

func runShapeCases(t *testing.T, cases []shapeCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v := c.value()
			if err := json.Unmarshal([]byte(c.in), v); err != nil {
				t.Fatalf("decode %s: %v", c.in, err)
			}
			out, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			for _, w := range c.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("encoded %s, want %s", out, w)
				}
			}
			for _, a := range c.avoid {
				if strings.Contains(string(out), a) {
					t.Errorf("encoded %s, must not contain %s", out, a)
				}
			}
		})
	}
}

func TestShapeCommon(t *testing.T) {
	runShapeCases(t, []shapeCase{
		// TS 29.502: anType is a mandatory AccessType and is not nullable.
		{
			name: "S01_SmContextCreateData_unset_anType_not_null", in: `{}`,
			value: func() any { return new(Smf_PDUSess_SmContextCreateData) }, avoid: []string{`"anType":null`},
		},
		{
			name: "S02_PduSessionCreateData_unset_anType_not_null", in: `{}`,
			value: func() any { return new(Smf_PDUSess_PduSessionCreateData) }, avoid: []string{`"anType":null`},
		},
		{
			name: "C01_SmContextCreateData_anType_kept", in: `{"anType":"3GPP_ACCESS"}`,
			value: func() any { return new(Smf_PDUSess_SmContextCreateData) }, want: []string{`"anType":"3GPP_ACCESS"`},
		},
		// Empty-struct types: any value used to fail the whole body.
		{
			name: "S03_DnnConfiguration_ipv4Index_integer", in: `{"pduSessionTypes":{"defaultSessionType":"IPV4"},"ipv4Index":1}`,
			value: func() any { return new(Udm_SDM_DnnConfiguration) }, want: []string{`"ipv4Index":1`},
		},
		{
			name: "S04_DnnConfiguration_ipv6Index_string", in: `{"pduSessionTypes":{"defaultSessionType":"IPV6"},"ipv6Index":"pool-a"}`,
			value: func() any { return new(Udm_SDM_DnnConfiguration) }, want: []string{`"ipv6Index":"pool-a"`},
		},
		{
			name: "S05_DnnUpfInfoItem_ipv4IndexList", in: `{"dnn":"internet","ipv4IndexList":[1,"pool-b"]}`,
			value: func() any { return new(Nrf_NFMgmt_DnnUpfInfoItem) }, want: []string{`"ipv4IndexList":[1,"pool-b"]`},
		},
		{
			name: "S06_AmData_odbPacketServices", in: `{"odbPacketServices":"ALL_PACKET_SERVICES"}`,
			value: func() any { return new(Udm_SDM_AccessAndMobilitySubscriptionData) },
			want:  []string{`"odbPacketServices":"ALL_PACKET_SERVICES"`},
		},
		{
			name: "S07_QosFlowProfile_additionalQosFlowInfo", in: `{"5qi":9,"additionalQosFlowInfo":"MORE_LIKELY"}`,
			value: func() any { return new(Smf_PDUSess_QosFlowProfile) }, want: []string{`"additionalQosFlowInfo":"MORE_LIKELY"`},
		},
		{
			name: "S08_SorInfo_steeringContainer", in: `{"steeringContainer":[{"plmnId":{"mcc":"208","mnc":"93"}}],"ackInd":false,"provisioningTime":"2026-12-01T00:00:00Z"}`,
			value: func() any { return new(Udm_SDM_SorInfo) }, want: []string{`"steeringContainer":[{"plmnId":{"mcc":"208","mnc":"93"}}]`},
		},
		{
			name: "S09_HssAuthenticationInfoResult_vectors", in: `{"hssAuthenticationVectors":[{"avType":"EPS_AKA","rand":"00","xres":"00","autn":"00","kasme":"00"}]}`,
			value: func() any { return new(Udm_UEAU_HssAuthenticationInfoResult) }, want: []string{`"hssAuthenticationVectors":[{`},
		},
		// LinksValueSchema: a single Link is as valid as an array of Links.
		{
			name: "S10_EapSession_single_link", in: `{"eapPayload":"AA==","_links":{"eap-session":{"href":"http://ausf/eap"}}}`,
			value: func() any { return new(Ausf_UEAU_EapSession) }, want: []string{`"eap-session":[{"href":"http://ausf/eap"}]`},
		},
		{
			name: "S11_UriList_single_self_link", in: `{"_links":{"self":{"href":"http://nrf/self"},"item":[{"href":"http://nrf/1"}]}}`,
			value: func() any { return new(Nrf_NFMgmt_UriList) }, want: []string{`"self":[{"href":"http://nrf/self"}]`},
		},
		{
			name: "C02_UriList_link_arrays", in: `{"_links":{"item":[{"href":"http://nrf/1"},{"href":"http://nrf/2"}]}}`,
			value: func() any { return new(Nrf_NFMgmt_UriList) }, want: []string{`"item":[{"href":"http://nrf/1"},{"href":"http://nrf/2"}]`},
		},
		// SmSubsData: the ExtendedSmSubsData object branch (shared data) must decode and encode.
		{
			name: "S12_SmSubsData_extended_object", in: `{"sharedSmSubsDataIds":["20893-sm1"]}`,
			value: func() any { return new(Udm_SDM_SmSubsData) }, want: []string{`{"sharedSmSubsDataIds":["20893-sm1"]}`},
		},
		{
			name: "C03_SmSubsData_array", in: `[{"singleNssai":{"sst":1}}]`,
			value: func() any { return new(Udm_SDM_SmSubsData) }, want: []string{`[{"singleNssai":{"sst":1}}]`},
		},
		// Integer widths: TS 29.571 Uint32 / Uint64 and the NGAP UE IDs do not fit in int32.
		// S13 (ChargingDataRequest.invocationSequenceNumber as uint32) waits for stage 2:
		// CHF and SMF still handle the sequence number as int32.
		{
			name: "S14_GrantedUnit_time_uint32", in: `{"time":4294967295}`,
			value: func() any { return new(Chf_ConvCharging_GrantedUnit) }, want: []string{`"time":4294967295`},
		},
		{
			name: "S15_VolumeMeasurement_packets_uint64", in: `{"totalNbOfPackets":5000000000}`,
			value: func() any { return new(Upf_EvtExpos_VolumeMeasurement) }, want: []string{`"totalNbOfPackets":5000000000`},
		},
		{
			name: "S16_AmfEventReport_refId_uint64", in: `{"type":"LOCATION_REPORT","state":{"active":true},"timeStamp":"2026-12-01T00:00:00Z","refId":18446744073709551615}`,
			value: func() any { return new(Amf_EvtExpos_AmfEventReport) }, want: []string{`"refId":18446744073709551615`},
		},
		{
			name: "S17_RegistrationContextContainer_initialAmfN2ApId", in: `{"initialAmfN2ApId":1099511627775}`,
			value: func() any { return new(Amf_Comm_RegistrationContextContainer) }, want: []string{`"initialAmfN2ApId":1099511627775`},
		},
		{
			name: "S18_N2ConnectionChargingInformation_ngap_ids", in: `{"amfUeNgapId":1099511627775,"ranUeNgapId":4294967295}`,
			value: func() any { return new(Chf_ConvCharging_N2ConnectionChargingInformation) },
			want:  []string{`"amfUeNgapId":1099511627775`, `"ranUeNgapId":4294967295`},
		},
		{
			name: "C04_ChargingDataRequest_small_values", in: `{"chargingId":7,"invocationSequenceNumber":1}`,
			value: func() any { return new(Chf_ConvCharging_ChargingDataRequest) },
			want:  []string{`"chargingId":7`, `"invocationSequenceNumber":1`},
		},
	})
}

// TS 29.518 ModifySubscription: a JSON Patch on /options/... updates the subscription options
// and must not be taken for an update of the event list.
func TestShapeAmfEventPatchBranch(t *testing.T) {
	var options ModifySubscriptionRequestBody
	if err := json.Unmarshal([]byte(`[{"op":"replace","path":"/options/expiry","value":"2026-12-31T00:00:00Z"}]`),
		&options); err != nil {
		t.Fatalf("decode option patch: %v", err)
	}
	t.Run("S19_option_patch_is_an_option_update", func(t *testing.T) {
		if len(options.AmfUpdateEventOptions) != 1 || len(options.AmfUpdateEventSubscriptions) != 0 {
			t.Errorf("options=%d subscriptions=%d, want 1 and 0",
				len(options.AmfUpdateEventOptions), len(options.AmfUpdateEventSubscriptions))
		}
	})
	var events ModifySubscriptionRequestBody
	if err := json.Unmarshal([]byte(`[{"op":"add","path":"/eventList/-","value":{"type":"LOCATION_REPORT"}}]`),
		&events); err != nil {
		t.Fatalf("decode event patch: %v", err)
	}
	t.Run("C05_event_patch_is_an_event_update", func(t *testing.T) {
		if len(events.AmfUpdateEventSubscriptions) != 1 || len(events.AmfUpdateEventOptions) != 0 {
			t.Errorf("subscriptions=%d options=%d, want 1 and 0",
				len(events.AmfUpdateEventSubscriptions), len(events.AmfUpdateEventOptions))
		}
	})
}
