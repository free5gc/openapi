package models

import (
	"encoding/json"
	"reflect"
	"testing"
)

// anN2ApId is the RAN UE NGAP ID (TS 38.413 9.3.3.2, 0..2^32-1). It is M in
// RegistrationContextContainer (TS 29.518 6.1.6.2.20) and C in MmContext
// (TS 29.518 6.1.6.2.34). hack/oss-overlay makes the field *int64; the generator
// alone produces int32 with omitempty. The tests only go through JSON, so they
// compile with any Go type and fail when a regeneration drops the overlay step
// (free5gc/openapi#74, free5gc/free5gc#1029).

type anN2ApIdHolder struct {
	name string
	new  func() any
}

var anN2ApIdHolders = []anN2ApIdHolder{
	{"RegistrationContextContainer", func() any { return new(Amf_Comm_RegistrationContextContainer) }},
	{"MmContext", func() any { return new(Amf_Comm_MmContext) }},
}

// anN2ApIdOnWire encodes v and returns the raw anN2ApId value, if present.
func anN2ApIdOnWire(t *testing.T, v any) (string, bool) {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("decode own output %s: %v", out, err)
	}
	raw, ok := m["anN2ApId"]
	return string(raw), ok
}

func TestAnN2ApIdZeroIsSent(t *testing.T) {
	for _, h := range anN2ApIdHolders {
		t.Run(h.name, func(t *testing.T) {
			v := h.new()
			if err := json.Unmarshal([]byte(`{"anN2ApId":0}`), v); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got, ok := anN2ApIdOnWire(t, v); !ok || got != "0" {
				t.Errorf("anN2ApId 0 must be sent as 0; present=%v value=%s", ok, got)
			}
		})
	}
}

func TestAnN2ApIdAbsentIsNotZero(t *testing.T) {
	// The target AMF answers 400 MANDATORY_IE_MISSING (TS 29.500 5.2.7.2) when the
	// container has no anN2ApId, so "absent" and 0 must decode differently.
	for _, h := range anN2ApIdHolders {
		t.Run(h.name, func(t *testing.T) {
			absent, zero := h.new(), h.new()
			if err := json.Unmarshal([]byte(`{}`), absent); err != nil {
				t.Fatalf("decode {}: %v", err)
			}
			if err := json.Unmarshal([]byte(`{"anN2ApId":0}`), zero); err != nil {
				t.Fatalf("decode 0: %v", err)
			}
			if reflect.DeepEqual(absent, zero) {
				t.Error("a body without anN2ApId decodes the same as anN2ApId 0")
			}
			if got, ok := anN2ApIdOnWire(t, absent); ok {
				t.Errorf("an absent anN2ApId must stay absent, got %s", got)
			}
		})
	}
}

func TestAnN2ApIdFullRange(t *testing.T) {
	const max = "4294967295" // 2^32-1, the largest RAN UE NGAP ID
	for _, h := range anN2ApIdHolders {
		t.Run(h.name, func(t *testing.T) {
			v := h.new()
			if err := json.Unmarshal([]byte(`{"anN2ApId":`+max+`}`), v); err != nil {
				t.Fatalf("anN2ApId %s does not decode: %v", max, err)
			}
			if got, ok := anN2ApIdOnWire(t, v); !ok || got != max {
				t.Errorf("anN2ApId %s must be sent unchanged; present=%v value=%s", max, ok, got)
			}
		})
	}
}
