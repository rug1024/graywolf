package webapi

import (
	"context"
	"encoding/json"
	"github.com/chrissnell/graywolf/pkg/aprs"
	"github.com/chrissnell/graywolf/pkg/packetlog"
	"github.com/chrissnell/graywolf/pkg/stationcache"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReceiveFilterAPIValidationAndLiveRoundTrip(t *testing.T) {
	srv, _ := newTestServer(t)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)
	for _, body := range []string{`{}`, `{"filter_dapnet":false,"ignore_stations":true}`, `{"filter_dapnet":false,"ignore_stations":true,"callsigns":["BAD-16"]}`} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/preferences/receive-filters", strings.NewReader(body)))
		if rec.Code != 400 {
			t.Fatalf("invalid body %s: %d", body, rec.Code)
		}
	}
	for _, enabled := range []bool{true, false} {
		raw, _ := json.Marshal(aprs.ReceiveFilterConfig{FilterDAPNET: false, IgnoreStations: enabled, Callsigns: []string{" dl0gy "}})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/preferences/receive-filters", strings.NewReader(string(raw))))
		if rec.Code != 200 {
			t.Fatalf("PUT %d %s", rec.Code, rec.Body.String())
		}
		if srv.store.ReceivePolicy().IgnoredCall("DL0GY-13") != enabled || srv.store.ReceivePolicy().FilterDAPNET() {
			t.Fatal("PUT did not publish live preference")
		}
		rec = httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/preferences/receive-filters", nil))
		var c aprs.ReceiveFilterConfig
		if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		if c.FilterDAPNET || c.IgnoreStations != enabled || len(c.Callsigns) != 1 || c.Callsigns[0] != "DL0GY" {
			t.Fatalf("GET %+v", c)
		}
	}
}

func TestReceiveFilterHidesHistoryAndInvalidatesMapDelta(t *testing.T) {
	srv, _ := newTestServer(t)
	cache := &mockStationCache{gen: 4, stations: []stationcache.Station{testStation("DL0GY-13", 35, -95, time.Now().Add(-time.Hour)), testStation("OTHER", 35, -95, time.Now().Add(-time.Hour))}}
	obj := testStation("WEATHER", 35, -95, time.Now())
	obj.IsObject = true
	obj.Source = "DL0GY-13"
	cache.stations = append(cache.stations, obj)
	mux := http.NewServeMux()
	RegisterStations(srv, mux, cache)
	first := getStations(t, mux, "bbox="+defaultBBox, nil)
	tag := first.Header().Get("ETag")
	rev := first.Header().Get("X-Receive-Filter-Revision")
	ctx := context.Background()
	if err := srv.store.UpsertReceiveFilters(ctx, aprs.ReceiveFilterConfig{FilterDAPNET: true, IgnoreStations: true, Callsigns: []string{"DL0GY"}}); err != nil {
		t.Fatal(err)
	}
	query := "bbox=" + defaultBBox + "&filter_revision=" + rev + "&since=" + time.Now().UTC().Format(time.RFC3339)
	second := getStations(t, mux, query, map[string]string{"If-None-Match": tag})
	if second.Code != 200 || second.Header().Get("X-Station-Snapshot") != "full" {
		t.Fatalf("policy change did not invalidate delta/ETag: code=%d headers=%v body=%s first=%v", second.Code, second.Header(), second.Body.String(), first.Header())
	}
	got := decodeStations(t, second)
	if len(got) != 1 || got[0].Callsign != "OTHER" {
		t.Fatalf("visible %+v", got)
	}
	if len(cache.stations) != 3 {
		t.Fatal("history mutated")
	}
	if err := srv.store.UpsertReceiveFilters(ctx, aprs.ReceiveFilterConfig{FilterDAPNET: true, Callsigns: []string{"DL0GY"}}); err != nil {
		t.Fatal(err)
	}
	third := getStations(t, mux, query, nil)
	if len(decodeStations(t, third)) != 3 {
		t.Fatal("disabled policy did not restore stored stations")
	}
}

func TestReceiveFilterLogBeforeNewestLimit(t *testing.T) {
	srv, _ := newTestServer(t)
	l := packetlog.New(packetlog.Config{Capacity: 256})
	for _, call := range []string{"OLD", "NEW", "DL0GY-13"} {
		l.Record(packetlog.Entry{Display: call + ">APRS:>status", Decoded: &aprs.DecodedAPRSPacket{Source: call}})
	}
	if err := srv.store.UpsertReceiveFilters(context.Background(), aprs.ReceiveFilterConfig{FilterDAPNET: true, IgnoreStations: true, Callsigns: []string{"DL0GY"}}); err != nil {
		t.Fatal(err)
	}
	h := listPackets(srv, l, nil)
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", "/api/packets?limit=1", nil))
	var got []packetDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Decoded.Source != "NEW" {
		t.Fatalf("newest allowed %+v", got)
	}
	if l.Len() != 3 {
		t.Fatal("packet history deleted")
	}
}
