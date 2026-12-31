package configstore

import (
	"context"
	"github.com/chrissnell/graywolf/pkg/aprs"
	"path/filepath"
	"testing"
)

func TestReceiveFiltersPersistAndPublish(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.GetReceiveFilters(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !c.FilterDAPNET || c.IgnoreStations || len(c.Callsigns) != 0 {
		t.Fatalf("defaults %+v", c)
	}
	p := s.ReceivePolicy()
	c = aprs.ReceiveFilterConfig{FilterDAPNET: false, IgnoreStations: true, Callsigns: []string{" dl0gy ", "DL0GY", "N0CALL-07"}}
	if err = s.UpsertReceiveFilters(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if p.FilterDAPNET() || !p.IgnoredCall("DL0GY-13") || !p.IgnoredCall("N0CALL-7") {
		t.Fatal("live policy not published")
	}
	s.Close()
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err = s.GetReceiveFilters(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if c.FilterDAPNET || !c.IgnoreStations || len(c.Callsigns) != 2 || !s.ReceivePolicy().IgnoredCall("DL0GY-13") {
		t.Fatalf("reopened %+v", c)
	}
	c.IgnoreStations = false
	if err = s.UpsertReceiveFilters(context.Background(), c); err != nil {
		t.Fatal(err)
	}
	if s.ReceivePolicy().IgnoredCall("DL0GY-13") {
		t.Fatal("false not saved")
	}
	for _, bad := range []string{"N0CALL-16", "N0CALL-1x", "N0CALL*", "TOOLONG7", "", "A-999"} {
		if _, err = NormalizeReceiveFilters(aprs.ReceiveFilterConfig{Callsigns: []string{bad}}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
