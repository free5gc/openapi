package models

// JSON shape regression tests for types that only the Rel-19 models have.

import (
	"encoding/json"
	"testing"
)

func TestShapeR19(t *testing.T) {
	runShapeCases(t, []shapeCase{
		// TS 29.505 TraceDataOrSharedTraceDataId: a TraceData object or a SharedDataId string.
		{
			name: "S20_TraceDataOrSharedTraceDataId_string", in: `"20893-trace1"`,
			value: func() any { return new(Udr_DR_TraceDataOrSharedTraceDataId) }, want: []string{`"20893-trace1"`},
		},
		{
			name: "C06_TraceDataOrSharedTraceDataId_object", in: `{"traceRef":"20893-4d2","traceDepth":"MINIMUM","neTypeList":"02","eventList":"01"}`,
			value: func() any { return new(Udr_DR_TraceDataOrSharedTraceDataId) }, want: []string{`"traceRef":"20893-4d2"`},
		},
		// TS 29.510 SelectionConditions: a ConditionItem or a ConditionGroup.
		{
			name: "S21_SelectionConditions_item", in: `{"consumerNfTypes":["AMF"],"dnnList":["internet"]}`,
			value: func() any { return new(Nrf_NFMgmt_SelectionConditions) },
			want:  []string{`"consumerNfTypes":["AMF"]`, `"dnnList":["internet"]`},
		},
		{
			name: "S22_SelectionConditions_group_of_items", in: `{"or":[{"consumerNfTypes":["SMF"]},{"dnnList":["ims"]}]}`,
			value: func() any { return new(Nrf_NFMgmt_SelectionConditions) },
			want:  []string{`"consumerNfTypes":["SMF"]`, `"dnnList":["ims"]`},
		},
		{
			name: "S23_NFProfile_selectionConditions_item", in: `{"nfInstanceId":"5c5d4ef4-0000-4000-8000-000000000001","nfType":"SMF","nfStatus":"REGISTERED","selectionConditions":{"consumerNfTypes":["AMF"]}}`,
			value: func() any { return new(Nrf_NFMgmt_NFProfile) }, want: []string{`"selectionConditions":{"consumerNfTypes":["AMF"]}`},
		},
		// Empty-struct types that PR #96 adds or starts to use.
		{
			name: "S24_SmPolicyContextData_uePolFailReport", in: `{"supi":"imsi-208930000000001","pduSessionId":1,"dnn":"internet","notificationUri":"http://smf/n","sliceInfo":{"sst":1},"uePolFailReport":"UE_NOT_RESPONDING"}`,
			value: func() any { return new(Pcf_SMPolCtrl_SmPolicyContextData) }, want: []string{`"uePolFailReport":"UE_NOT_RESPONDING"`},
		},
		{
			name: "S25_DnnSmfInfoItem_ipv4IndexList", in: `{"dnn":"internet","ipv4IndexList":[2]}`,
			value: func() any { return new(Nrf_NFMgmt_DnnSmfInfoItem) }, want: []string{`"ipv4IndexList":[2]`},
		},
		// Integer widths in models that PR #96 adds.
		{
			name: "S26_SmfEventSubscription_bundle_and_reference", in: `{"event":"PDU_SES_EST","bundleId":4294967295,"referenceId":18446744073709551615}`,
			value: func() any { return new(Smf_EvtExpos_EventSubscription) },
			want:  []string{`"bundleId":4294967295`, `"referenceId":18446744073709551615`},
		},
	})
}

func TestShapeAmfSetLevelBulkPatchBranch(t *testing.T) {
	var body ModifyAMFSetLevelBulkSubscriptionRequestBody
	if err := json.Unmarshal([]byte(`[{"op":"replace","path":"/options/expiry","value":"2026-12-31T00:00:00Z"}]`),
		&body); err != nil {
		t.Fatalf("decode option patch: %v", err)
	}
	t.Run("S27_bulk_option_patch_is_an_option_update", func(t *testing.T) {
		if len(body.AmfUpdateEventOptions) != 1 || len(body.AmfUpdateEventSubscriptions) != 0 {
			t.Errorf("options=%d subscriptions=%d, want 1 and 0",
				len(body.AmfUpdateEventOptions), len(body.AmfUpdateEventSubscriptions))
		}
	})
}
