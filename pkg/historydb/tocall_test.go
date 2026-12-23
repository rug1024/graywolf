package historydb

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/stationcache"
)

func TestTocallSurvivesRestartPerOrigin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	e := stationcache.CacheEntry{Key: "stn:TEST", Callsign: "TEST", ToCall: "APLRG1",
		HasPos: true, Lat: 51, Lon: 7, Direction: "IS", Via: "is", Timestamp: time.Now()}
	if err := db.WriteEntries(stationcache.ReceptionHistoryEntries([]stationcache.CacheEntry{e})); err != nil {
		t.Fatal(err)
	}
	e.ToCall, e.HasPos = "", false
	if err := db.WriteEntries(stationcache.ReceptionHistoryEntries([]stationcache.CacheEntry{e})); err != nil {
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
	got, err := db.LoadRecent(time.Hour, 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("missing aggregate/source records: %+v", got)
	}
	for key, s := range got {
		if s.ToCall != "APLRG1" {
			t.Fatalf("%s lost identity: %+v", key, s)
		}
	}
}

func TestTocallMigrationPreservesLegacyStationsWithoutGuessing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	e := stationcache.CacheEntry{Key: "stn:TEST-10", Callsign: "TEST-10", HasPos: true,
		Lat: 51, Lon: 7, Direction: "IS", Timestamp: time.Now()}
	if err := db.WriteEntries([]stationcache.CacheEntry{e}); err != nil {
		t.Fatal(err)
	}
	if err := db.db.Exec("ALTER TABLE stations DROP COLUMN tocall").Error; err != nil {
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
	got, err := db.LoadRecent(time.Hour, 200)
	if err != nil {
		t.Fatal(err)
	}
	s := got[e.Key]
	if s == nil || len(s.Positions) != 1 || s.ToCall != "" {
		t.Fatalf("legacy station changed: %+v", s)
	}
}
