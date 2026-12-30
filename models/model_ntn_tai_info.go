/*
 * 3GPP TS 29.571 NtnTaiInfo (Release 17).
 */

package models

// Contains NR NTN TAI Information.
type NtnTaiInfo struct {
	PlmnId *PlmnIdNid `json:"plmnId" yaml:"plmnId" bson:"plmnId"`

	TacList []string `json:"tacList" yaml:"tacList" bson:"tacList"`

	DerivedTac string `json:"derivedTac,omitempty" yaml:"derivedTac,omitempty" bson:"derivedTac,omitempty"`
}
