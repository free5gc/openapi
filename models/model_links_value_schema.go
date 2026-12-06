// Hand-written, not generated: kept across regeneration by hack/oss-overlay.

package models

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// LinksValueSchema of 3GPP TS 29.571 is oneOf an array of Link or a single Link. The generator
// maps _links to map[string][]Link, so a peer that sends the single-Link form makes the whole
// body fail to decode. model_ausf_ueau_ue_authentication_ctx_links.go already accepts both
// forms for UEAuthenticationCtx; the methods below do the same for the other bodies with
// _links. Encoding is unchanged (always an array).

func decodeLinksValues(raw map[string]json.RawMessage) (map[string][]Link, error) {
	if raw == nil {
		return nil, nil
	}
	links := make(map[string][]Link, len(raw))
	for key, value := range raw {
		value = bytes.TrimSpace(value)
		switch {
		case len(value) == 0:
			return nil, fmt.Errorf("empty link value for %q", key)
		case value[0] == '{':
			var link Link
			if err := json.Unmarshal(value, &link); err != nil {
				return nil, fmt.Errorf("decode link %q: %w", key, err)
			}
			links[key] = []Link{link}
		case value[0] == '[':
			var list []Link
			if err := json.Unmarshal(value, &list); err != nil {
				return nil, fmt.Errorf("decode links %q: %w", key, err)
			}
			links[key] = list
		default:
			return nil, fmt.Errorf("invalid link value for %q", key)
		}
	}
	return links, nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *Ausf_UEAU_EapSession) UnmarshalJSON(data []byte) error {
	type Alias Ausf_UEAU_EapSession
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = Ausf_UEAU_EapSession(decoded)
	return nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *Ausf_UEAU_ProSeEapSession) UnmarshalJSON(data []byte) error {
	type Alias Ausf_UEAU_ProSeEapSession
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = Ausf_UEAU_ProSeEapSession(decoded)
	return nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *Ausf_UEAU_ProSeAuthenticationCtx) UnmarshalJSON(data []byte) error {
	type Alias Ausf_UEAU_ProSeAuthenticationCtx
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = Ausf_UEAU_ProSeAuthenticationCtx(decoded)
	return nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *EapAuthMethodResponse200) UnmarshalJSON(data []byte) error {
	type Alias EapAuthMethodResponse200
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = EapAuthMethodResponse200(decoded)
	return nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *ProseAuthResponse200) UnmarshalJSON(data []byte) error {
	type Alias ProseAuthResponse200
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = ProseAuthResponse200(decoded)
	return nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *Nrf_NFMgmt_UriList) UnmarshalJSON(data []byte) error {
	type Alias Nrf_NFMgmt_UriList
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = Nrf_NFMgmt_UriList(decoded)
	return nil
}

// UnmarshalJSON accepts a single Link as well as an array of Links for each _links entry.
func (o *Nrf_Bootstrapping_BootstrappingInfo) UnmarshalJSON(data []byte) error {
	type Alias Nrf_Bootstrapping_BootstrappingInfo
	var decoded Alias
	raw := struct {
		*Alias
		Links map[string]json.RawMessage `json:"_links"`
	}{Alias: &decoded}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	links, err := decodeLinksValues(raw.Links)
	if err != nil {
		return err
	}
	decoded.Links = links
	*o = Nrf_Bootstrapping_BootstrappingInfo(decoded)
	return nil
}
