// Hand-written, not generated: kept across regeneration by hack/oss-overlay.

package models

import (
	"bytes"
	"encoding/json"
)

// MarshalJSON encodes TraceDataOrSharedTraceDataId of 3GPP TS 29.505: the SharedDataId string
// when SharedTraceDataId is set, the TraceData object otherwise.
func (o Udr_DR_TraceDataOrSharedTraceDataId) MarshalJSON() ([]byte, error) {
	if o.SharedTraceDataId != "" {
		return json.Marshal(o.SharedTraceDataId)
	}
	type Alias Udr_DR_TraceDataOrSharedTraceDataId
	return json.Marshal(Alias(o))
}

// UnmarshalJSON accepts both branches of the oneOf: a SharedDataId string or a TraceData object.
func (o *Udr_DR_TraceDataOrSharedTraceDataId) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	if len(data) > 0 && data[0] == '"' {
		var id string
		if err := json.Unmarshal(data, &id); err != nil {
			return err
		}
		*o = Udr_DR_TraceDataOrSharedTraceDataId{SharedTraceDataId: id}
		return nil
	}
	type Alias Udr_DR_TraceDataOrSharedTraceDataId
	var v Alias
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*o = Udr_DR_TraceDataOrSharedTraceDataId(v)
	return nil
}
