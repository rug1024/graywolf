package historydb

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/stationcache"
)

func TestNetworkRollbackPreservesHistoryWithoutOriginDuplicates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate the additive schema left by the retired network-filter builds.
	for _, sql := range []string{
		`ALTER TABLE stations ADD COLUMN gated INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE stations ADD COLUMN last_direct_heard DATETIME`,
		`ALTER TABLE stations ADD COLUMN tocall TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE positions ADD COLUMN gated INTEGER NOT NULL DEFAULT 0`,
	} {
		if err := db.db.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	entry := stationcache.CacheEntry{
		Key: "stn:RX1ABC-7", Callsign: "RX1ABC-7", Symbol: [2]byte{'/', '['},
		Source: "kiss-tnc", Via: "rf", Direction: "RX", Channel: 4,
		HasPos: true, Lat: 51.5, Lon: 7.2, Timestamp: time.Now().Add(-time.Minute),
	}
	origin := entry
	origin.Key = "rx:rf:4:" + entry.Key
	origin.Lat = 52
	if err := db.WriteEntries([]stationcache.CacheEntry{entry, origin}); err != nil {
		t.Fatal(err)
	}
	if err := db.db.Exec(`UPDATE stations SET tocall = 'APLRT1'`).Error; err != nil {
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
	stations, err := db.LoadRecent(time.Hour, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(stations) != 1 || stations[entry.Key] == nil {
		t.Fatalf("expected only aggregate station, got %+v", stations)
	}
	station := stations[entry.Key]
	if station.Channel != 4 || len(station.Positions) != 1 || station.Positions[0].Lat != 51.5 {
		t.Fatalf("aggregate reception changed: %+v", station)
	}
	var rows int64
	if err := db.db.Raw(`SELECT COUNT(*) FROM stations WHERE tocall = 'APLRT1'`).Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if rows != 2 {
		t.Fatalf("existing history records/extra columns lost: %d rows", rows)
	}
	entry.Lat = 51.6
	entry.Timestamp = time.Now()
	if err := db.WriteEntries([]stationcache.CacheEntry{entry}); err != nil {
		t.Fatal(err)
	}
	stations, err = db.LoadRecent(time.Hour, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(stations) != 1 || len(stations[entry.Key].Positions) != 2 || stations[entry.Key].Positions[0].Lat != entry.Lat {
		t.Fatalf("writing history after rollback failed: %+v", stations)
	}
}
