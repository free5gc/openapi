// Hand-written, not generated: kept across regeneration by hack/oss-overlay.

package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
)

// The generator emits the oneOf/anyOf schemas below as empty structs, which cannot decode any
// value: a body that carries one of them fails to decode as a whole. hack/oss-overlay gives each
// a Raw field, and these methods keep the JSON value as received and send it back unchanged.
//
//	Udm_SDM_IpIndex                         anyOf integer, string (TS 29.503)
//	Udm_SDM_SteeringContainer               oneOf array(SteeringInfo), SecuredPacket (TS 29.503)
//	Ausf_SoRProt_SteeringContainer          the same container in TS 29.509
//	Udm_UEAU_HssAuthenticationVectors       oneOf three arrays of authentication vectors (TS 29.503)
//	Chf_ConvCharging_EnhancedDiagnostics5G  RanNasCauseList (TS 32.291), also OfflineOnlyCharging

func marshalRawJSON(raw json.RawMessage) ([]byte, error) {
	if len(raw) == 0 {
		return []byte("null"), nil
	}
	return raw, nil
}

func unmarshalRawJSON(dst *json.RawMessage, data []byte) error {
	data = bytes.TrimSpace(data)
	if !json.Valid(data) {
		return errors.New("invalid JSON value")
	}
	*dst = append((*dst)[:0], data...)
	return nil
}

func (o Udm_SDM_IpIndex) MarshalJSON() ([]byte, error) { return marshalRawJSON(o.Raw) }

func (o *Udm_SDM_IpIndex) UnmarshalJSON(data []byte) error { return unmarshalRawJSON(&o.Raw, data) }

// NewUdmSdmIpIndexInt returns an IpIndex sent as an integer.
func NewUdmSdmIpIndexInt(v int64) Udm_SDM_IpIndex {
	return Udm_SDM_IpIndex{Raw: json.RawMessage(strconv.FormatInt(v, 10))}
}

// NewUdmSdmIpIndexString returns an IpIndex sent as a string.
func NewUdmSdmIpIndexString(v string) Udm_SDM_IpIndex {
	b, err := json.Marshal(v)
	if err != nil {
		return Udm_SDM_IpIndex{}
	}
	return Udm_SDM_IpIndex{Raw: b}
}

// AsInt returns the IP index when it was sent as an integer.
func (o Udm_SDM_IpIndex) AsInt() (int64, bool) {
	v, err := strconv.ParseInt(string(o.Raw), 10, 64)
	return v, err == nil
}

// AsString returns the IP index when it was sent as a string.
func (o Udm_SDM_IpIndex) AsString() (string, bool) {
	var s string
	if len(o.Raw) == 0 || o.Raw[0] != '"' || json.Unmarshal(o.Raw, &s) != nil {
		return "", false
	}
	return s, true
}

func (o Udm_SDM_SteeringContainer) MarshalJSON() ([]byte, error) { return marshalRawJSON(o.Raw) }

func (o *Udm_SDM_SteeringContainer) UnmarshalJSON(data []byte) error {
	return unmarshalRawJSON(&o.Raw, data)
}

func (o Ausf_SoRProt_SteeringContainer) MarshalJSON() ([]byte, error) { return marshalRawJSON(o.Raw) }

func (o *Ausf_SoRProt_SteeringContainer) UnmarshalJSON(data []byte) error {
	return unmarshalRawJSON(&o.Raw, data)
}

func (o Udm_UEAU_HssAuthenticationVectors) MarshalJSON() ([]byte, error) {
	return marshalRawJSON(o.Raw)
}

func (o *Udm_UEAU_HssAuthenticationVectors) UnmarshalJSON(data []byte) error {
	return unmarshalRawJSON(&o.Raw, data)
}

func (o Chf_ConvCharging_EnhancedDiagnostics5G) MarshalJSON() ([]byte, error) {
	return marshalRawJSON(o.Raw)
}

func (o *Chf_ConvCharging_EnhancedDiagnostics5G) UnmarshalJSON(data []byte) error {
	return unmarshalRawJSON(&o.Raw, data)
}

func (o Chf_OfflineOnlyCharging_EnhancedDiagnostics5G) MarshalJSON() ([]byte, error) {
	return marshalRawJSON(o.Raw)
}

func (o *Chf_OfflineOnlyCharging_EnhancedDiagnostics5G) UnmarshalJSON(data []byte) error {
	return unmarshalRawJSON(&o.Raw, data)
}
