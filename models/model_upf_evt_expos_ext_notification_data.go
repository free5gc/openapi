// Hand-written, not generated: kept across regeneration by hack/oss-overlay.

package models

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Upf_EvtExpos_ExtNotificationData is ExtNotificationData of 3GPP TS 29.564: oneOf a single
// NotificationData, or an array of 2..N NotificationData when bulk event reporting (BERMS) is
// supported. The generator collapses the oneOf to a slice. This type stays a slice, so a
// []Upf_EvtExpos_NotificationData can still be assigned to it, but it encodes a single entry as
// an object and accepts both forms when decoding.
type Upf_EvtExpos_ExtNotificationData []Upf_EvtExpos_NotificationData

// MarshalJSON encodes one notification as an object and several as an array.
func (d Upf_EvtExpos_ExtNotificationData) MarshalJSON() ([]byte, error) {
	switch len(d) {
	case 0:
		return nil, errors.New("ExtNotificationData needs at least one NotificationData")
	case 1:
		return json.Marshal(d[0])
	default:
		return json.Marshal([]Upf_EvtExpos_NotificationData(d))
	}
}

// UnmarshalJSON accepts a NotificationData object as well as an array of NotificationData.
func (d *Upf_EvtExpos_ExtNotificationData) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	if len(data) > 0 && data[0] == '{' {
		var one Upf_EvtExpos_NotificationData
		if err := json.Unmarshal(data, &one); err != nil {
			return err
		}
		*d = Upf_EvtExpos_ExtNotificationData{one}
		return nil
	}
	var many []Upf_EvtExpos_NotificationData
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*d = many
	return nil
}
