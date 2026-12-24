package packetlog

import (
	"fmt"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/aprs"
)

func TestSearchAndDirectionApplyBeforeLimit(t *testing.T) {
	l := New(Config{Capacity: 300, MaxAge: time.Hour})
	base := time.Now().Add(-4 * time.Minute)
	for i := 0; i < 2; i++ {
		l.Record(Entry{Timestamp: base.Add(time.Duration(i) * time.Second), Channel: 4,
			Direction: DirRX, Source: "kiss-tnc", Display: fmt.Sprintf("DA6PG-7>APLRT1:position %d", i)})
	}
	for i := 0; i < 150; i++ {
		l.Record(Entry{Timestamp: base.Add(time.Minute + time.Duration(i)*time.Second), Direction: DirIS,
			Source: "igate-is", Display: fmt.Sprintf("OTHER%d>APRS:position", i)})
	}
	got := l.Query(Filter{Search: " da6pg-7 ", Direction: DirRX, Limit: 1})
	if len(got) != 1 || got[0].Display != "DA6PG-7>APLRT1:position 1" || got[0].Channel != 4 {
		t.Fatalf("RF packet hidden behind newer Internet traffic: %+v", got)
	}
	if got := l.Query(Filter{Direction: DirRX, Limit: 100}); len(got) != 2 {
		t.Fatalf("RX filter capped before matching: %+v", got)
	}
}

func TestSearchMatchesDisplayAndDecodedCallsignsLiterally(t *testing.T) {
	l := New(Config{Capacity: 10})
	l.Record(Entry{Direction: DirRX, Source: "kiss-tnc", Display: "OTHER>APRS,DA6PG-7*:text"})
	l.Record(Entry{Direction: DirIS, Source: "igate-is", Decoded: &aprs.DecodedAPRSPacket{Source: "DA6PG-7", Dest: "APLRT1"}})
	l.Record(Entry{Direction: DirRX, Source: "kiss-tnc", Display: "OTHER>APRS:special &q=*"})
	for _, tt := range []struct {
		search string
		want   int
	}{
		{"DA6PG-7", 2}, {"aplrt1", 1}, {"&q=*", 1}, {"kiss-tnc", 0}, {"  ", 3}, {"absent", 0},
	} {
		if got := l.Query(Filter{Search: tt.search}); len(got) != tt.want {
			t.Errorf("search %q: got %d entries, want %d", tt.search, len(got), tt.want)
		}
	}
}
