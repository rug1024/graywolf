package stationcache

import (
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/aprs"
)

func TestExtractEntryKeepsSenderTocallInsideThirdParty(t *testing.T) {
	inner := &aprs.DecodedAPRSPacket{Source: "TRACKER-7", Dest: "APLRT1",
		Position: &aprs.Position{Latitude: 51, Longitude: 7}}
	outer := &aprs.DecodedAPRSPacket{Source: "GATE-10", Dest: "APLRG1", ThirdParty: inner}
	entries := ExtractEntry(outer, "kiss", "RX", 4)
	if len(entries) != 1 || entries[0].ToCall != "APLRT1" || entries[0].Callsign != "TRACKER-7" {
		t.Fatalf("gateway identity leaked to tracker: %+v", entries)
	}
}

func TestTocallIsIndependentPerReceptionAndSurvivesEmptyMetadata(t *testing.T) {
	c := newTestCache(t)
	gate := stationEntry("stn:TEST", "TEST", 51, 7)
	gate.Channel, gate.ToCall = 1, "APLRG1"
	tracker := gate
	tracker.Channel, tracker.ToCall = 2, "APLRT1"
	c.Update([]CacheEntry{gate, tracker})
	metadata := gate
	metadata.HasPos, metadata.ToCall = false, ""
	c.Update([]CacheEntry{metadata})
	got := c.QueryBBox(BBox{0, -180, 90, 180}, time.Hour)[0]
	for _, view := range got.Receptions {
		want := "APLRG1"
		if view.Channel == 2 {
			want = "APLRT1"
		}
		if view.ToCall != want {
			t.Fatalf("channel %d TOCALL = %q, want %q", view.Channel, view.ToCall, want)
		}
	}
}
