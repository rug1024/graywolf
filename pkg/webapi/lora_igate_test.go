package webapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/stationcache"
)

func TestStationDTOLoRaIGateUsesOwnIdentityAndExcludesObjects(t *testing.T) {
	now := time.Now()
	gate := testStation("GATE-10", 51, 7, now)
	gate.ToCall, gate.Direction, gate.Via = "APLRG1", "IS", "is"
	tracker := testStation("TRACKER-7", 51, 7, now)
	tracker.ToCall, tracker.Path = "APLRT1", []string{"GATE-10*"}
	gate.Receptions = []stationcache.Station{gate, tracker}
	got := stationToDTO(gate, false, false, nil, now.Add(-time.Hour))
	if !got.IsLoRaIGate || got.ToCall != "APLRG1" || !got.Receptions[0].IsLoRaIGate || got.Receptions[1].IsLoRaIGate {
		t.Fatalf("sender/relay identities mixed: %+v", got)
	}
	gate.IsObject = true
	if stationToDTO(gate, false, false, nil, now.Add(-time.Hour)).IsLoRaIGate {
		t.Fatal("an object advertised by a gateway is not itself a gateway")
	}
	// Delta clients merge fields over their old station record. An explicit
	// false must clear a previous true classification after a device change.
	trackerDTO := stationToDTO(tracker, true, false, nil, now.Add(-time.Hour))
	data, err := json.Marshal(trackerDTO)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if value, exists := payload["is_lora_igate"]; !exists || value != false {
		t.Fatalf("false classification missing from delta: %s", data)
	}
}
