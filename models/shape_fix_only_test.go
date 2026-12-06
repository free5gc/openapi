package models

// Tests of the hand-written oneOf types added by hack/oss-overlay.

import (
	"encoding/json"
	"testing"
)

func TestShapeFixExtNotificationData(t *testing.T) {
	var d Upf_EvtExpos_ExtNotificationData
	if err := json.Unmarshal([]byte(`{"notificationItems":[{"eventType":"USER_DATA_USAGE_MEASURES"}]}`), &d); err != nil || len(d) != 1 {
		t.Fatalf("object: len=%d err=%v", len(d), err)
	}
	if err := json.Unmarshal([]byte(`[{"notificationItems":[]},{"notificationItems":[]}]`), &d); err != nil || len(d) != 2 {
		t.Fatalf("array: len=%d err=%v", len(d), err)
	}
	if _, err := json.Marshal(Upf_EvtExpos_ExtNotificationData{}); err == nil {
		t.Fatal("an empty ExtNotificationData must not encode")
	}
}

func TestShapeFixIpIndex(t *testing.T) {
	if v, ok := NewUdmSdmIpIndexInt(3).AsInt(); !ok || v != 3 {
		t.Fatalf("AsInt: %d %v", v, ok)
	}
	if v, ok := NewUdmSdmIpIndexString("pool-a").AsString(); !ok || v != "pool-a" {
		t.Fatalf("AsString: %q %v", v, ok)
	}
	if _, ok := NewUdmSdmIpIndexInt(3).AsString(); ok {
		t.Fatal("an integer index is not a string")
	}
}

func TestShapeFixAmfPatchMixed(t *testing.T) {
	var body ModifySubscriptionRequestBody
	err := json.Unmarshal([]byte(`[{"op":"replace","path":"/options/expiry","value":"2026-12-31T00:00:00Z"},`+
		`{"op":"add","path":"/eventList/-","value":{"type":"LOCATION_REPORT"}}]`), &body)
	if err == nil {
		t.Fatal("a patch that mixes option and event items must be rejected")
	}
}
