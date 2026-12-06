// Hand-written, not generated: kept across regeneration by hack/oss-overlay.

package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
)

// decode.OneOf picks the first struct field that strictly decodes the body. That is wrong for
// the oneOf types below, so hack/oss-overlay points their generated JSON methods here.

// unmarshalAmfUpdateBody decodes the JSON Patch body of Namf_EventExposure ModifySubscription
// and ModifyAMFSetLevelBulkSubscription (3GPP TS 29.518): an array of
// AmfUpdateEventSubscriptionItem, or an array of one AmfUpdateEventOptionItem. In Rel-19 both
// items have the same members (op, path, value), so only the path tells them apart: option items
// address /options/... (expiry, notifFlag, mutingExcInstructions).
func unmarshalAmfUpdateBody(
	data []byte,
	subscriptions *[]Amf_EvtExpos_AmfUpdateEventSubscriptionItem,
	options *[]Amf_EvtExpos_AmfUpdateEventOptionItem,
) error {
	var items []struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	if len(items) == 0 {
		return errors.New("empty JSON Patch document")
	}
	optionItems := 0
	for _, item := range items {
		if strings.HasPrefix(item.Path, "/options/") {
			optionItems++
		}
	}
	switch optionItems {
	case 0:
		return json.Unmarshal(data, subscriptions)
	case len(items):
		return json.Unmarshal(data, options)
	default:
		return errors.New("JSON Patch document mixes subscription and option items")
	}
}

// smSubsDataExtended is ExtendedSmSubsData of 3GPP TS 29.503, the object branch of SmSubsData.
type smSubsDataExtended struct {
	SharedSmSubsDataIds  []string                                    `json:"sharedSmSubsDataIds"`
	IndividualSmSubsData []Udm_SDM_SessionManagementSubscriptionData `json:"individualSmSubsData,omitempty"`
}

// marshalSmSubsData encodes SmSubsData of 3GPP TS 29.503: oneOf an array of
// SessionManagementSubscriptionData, or an ExtendedSmSubsData object when shared data is used.
func marshalSmSubsData(o Udm_SDM_SmSubsData) ([]byte, error) {
	if len(o.SharedSmSubsDataIds) != 0 {
		return json.Marshal(smSubsDataExtended{o.SharedSmSubsDataIds, o.IndividualSmSubsData})
	}
	if len(o.IndividualSmSubsData) == 0 {
		return nil, errors.New("SmSubsData needs individual or shared subscription data")
	}
	return json.Marshal(o.IndividualSmSubsData)
}

// unmarshalSmSubsData accepts both branches of SmSubsData.
func unmarshalSmSubsData(data []byte, o *Udm_SDM_SmSubsData) error {
	data = bytes.TrimSpace(data)
	switch {
	case bytes.Equal(data, []byte("null")):
		return nil
	case len(data) > 0 && data[0] == '[':
		var individual []Udm_SDM_SessionManagementSubscriptionData
		if err := json.Unmarshal(data, &individual); err != nil {
			return err
		}
		*o = Udm_SDM_SmSubsData{IndividualSmSubsData: individual}
		return nil
	case len(data) > 0 && data[0] == '{':
		var extended smSubsDataExtended
		if err := json.Unmarshal(data, &extended); err != nil {
			return err
		}
		*o = Udm_SDM_SmSubsData{
			SharedSmSubsDataIds:  extended.SharedSmSubsDataIds,
			IndividualSmSubsData: extended.IndividualSmSubsData,
		}
		return nil
	default:
		return errors.New("SmSubsData must be an array or an object")
	}
}
