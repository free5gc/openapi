package models

import (
	"encoding/json"
	"testing"
)

func TestNrLocationNtnTaiInfoJSON(t *testing.T) {
	// Attribute names of TS 29.571 NtnTaiInfo
	const body = `{"ntnTaiInfo":{"plmnId":{"mcc":"208","mnc":"93"},"tacList":["000001","000002"],"derivedTac":"000001"}}`

	var location NrLocation
	if err := json.Unmarshal([]byte(body), &location); err != nil {
		t.Fatal(err)
	}
	info := location.NtnTaiInfo
	if info == nil || info.PlmnId.Mnc != "93" || len(info.TacList) != 2 || info.DerivedTac != "000001" {
		t.Fatalf("unexpected ntnTaiInfo: %+v", info)
	}
	out, err := json.Marshal(location)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != body {
		t.Errorf("marshal = %s, want %s", out, body)
	}
}
