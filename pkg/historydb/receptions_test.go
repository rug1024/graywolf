package historydb

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/stationcache"
)

func TestReceptionHistorySurvivesRestartAndObjectKill(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().Add(-time.Minute)
	mesh := stationcache.CacheEntry{Key: "obj:TEST_%", Callsign: "TEST_%", IsObject: true,
		HasPos: true, Lat: 51, Lon: 7, Via: "rf", Direction: "RX", Channel: 3,
		Timestamp: base, Weather: &stationcache.Weather{Temp: 40, HasTemp: true}}
	vhf := mesh
	vhf.Channel, vhf.Hops, vhf.Weather, vhf.Timestamp = 1, 1, nil, base.Add(time.Second)
	gated := mesh
	gated.Gated, gated.Channel, gated.Weather, gated.Timestamp = true, 2, nil, base.Add(2*time.Second)
	other := vhf
	other.Key, other.Callsign = "obj:TEST_X", "TEST_X"
	if err := db.WriteEntries(stationcache.ReceptionHistoryEntries([]stationcache.CacheEntry{mesh, vhf, gated, other})); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	load := func() []stationcache.Station {
		t.Helper()
		records, err := db.LoadRecent(time.Hour, stationcache.MaxTrailLen)
		if err != nil {
			t.Fatal(err)
		}
		cache := stationcache.NewMemCache(time.Hour)
		defer cache.Close()
		cache.Hydrate(records)
		return cache.QueryBBox(stationcache.BBox{SwLat: 50, SwLon: 6, NeLat: 52, NeLon: 8}, time.Hour)
	}
	got := load()
	if len(got) != 2 {
		t.Fatalf("reserved history leaked as map stations: %+v", got)
	}
	for _, station := range got {
		if station.Key != mesh.Key {
			continue
		}
		if len(station.Receptions) != 3 || !station.LastDirectHeard.Equal(base) {
			t.Fatalf("lost origins/direct timestamp: %+v", station)
		}
		for _, view := range station.Receptions {
			if len(view.Positions) != 1 || view.Positions[0].Channel != view.Channel {
				t.Fatalf("mixed positions: %+v", view)
			}
			switch view.Channel {
			case 3:
				if view.Weather == nil || view.Weather.Temp != 40 || !view.LastDirectHeard.Equal(base) {
					t.Fatalf("lost mesh metadata: %+v", view)
				}
			case 2:
				if !view.Gated || !view.Positions[0].Gated || !view.LastDirectHeard.IsZero() {
					t.Fatalf("gated origin became direct: %+v", view)
				}
			}
		}
	}
	if err := db.WriteEntries(stationcache.ReceptionHistoryEntries([]stationcache.CacheEntry{{Key: mesh.Key, Killed: true}})); err != nil {
		t.Fatal(err)
	}
	got = load()
	if len(got) != 1 || got[0].Key != other.Key {
		t.Fatalf("object kill missed origins or matched wildcard: %+v", got)
	}
}

func TestStaticGatedFixPersistsWithoutBecomingDirect(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	gated := stationcache.CacheEntry{Key: "stn:TEST", Callsign: "TEST", HasPos: true,
		Lat: 51, Lon: 7, Direction: "RX", Gated: true, Timestamp: time.Now().Add(-time.Second)}
	if err := db.WriteEntries([]stationcache.CacheEntry{gated}); err != nil {
		t.Fatal(err)
	}
	gated.Timestamp = time.Now()
	if err := db.WriteEntries([]stationcache.CacheEntry{gated}); err != nil {
		t.Fatal(err)
	}
	got, err := db.LoadRecent(time.Hour, 200)
	if err != nil {
		t.Fatal(err)
	}
	s := got[gated.Key]
	if !s.Gated || !s.Positions[0].Gated || !s.LastDirectHeard.IsZero() {
		t.Fatalf("gated fix restored as direct: %+v", s)
	}
}
