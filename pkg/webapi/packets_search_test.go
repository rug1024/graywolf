package webapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/packetlog"
)

func TestListPacketsSearchFindsRFPacketOutsideLatestGlobalHundred(t *testing.T) {
	log := packetlog.New(packetlog.Config{Capacity: 300, MaxAge: time.Hour})
	base := time.Now().Add(-4 * time.Minute)
	log.Record(packetlog.Entry{Timestamp: base, Channel: 4, Direction: packetlog.DirRX,
		Source: "kiss-tnc", Display: "DA6PG-7>APLRT1:synthetic test position"})
	for i := 0; i < 150; i++ {
		log.Record(packetlog.Entry{Timestamp: base.Add(time.Minute + time.Duration(i)*time.Second), Direction: packetlog.DirIS,
			Source: "igate-is", Display: fmt.Sprintf("OTHER%d>APRS:synthetic Internet packet", i)})
	}
	mux := http.NewServeMux()
	RegisterPackets(nil, mux, log, nil)
	for _, tt := range []struct {
		query string
		want  int
	}{
		{"limit=100", 100},
		{"limit=100&q=da6pg-7", 1},
		{"limit=100&direction=RX", 1},
		{"limit=100&q=DA6PG-7&direction=RX&channel=4", 1},
		{"limit=100&q=DA6PG-7&direction=IS", 0},
	} {
		t.Run(tt.query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/packets?"+tt.query, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			var got []packetDTO
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if len(got) != tt.want {
				t.Fatalf("got %d entries, want %d", len(got), tt.want)
			}
			if tt.want == 1 && (got[0].Channel != 4 || got[0].Direction != packetlog.DirRX) {
				t.Fatalf("wrong reception: %+v", got[0])
			}
		})
	}
}
