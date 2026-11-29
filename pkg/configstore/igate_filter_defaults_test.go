package configstore

import (
	"context"
	"testing"
)

func TestIGateRfFilterDefaultAndSavedDisabledState(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	// Omit enabled to exercise SQLite's model-generated column default.
	if err := s.db.Model(&IGateRfFilter{}).Create(map[string]interface{}{
		"channel": 1, "type": "message_dest", "pattern": "K1ABC",
	}).Error; err != nil {
		t.Fatal(err)
	}
	filters, err := s.ListIGateRfFilters(ctx)
	if err != nil || len(filters) != 1 {
		t.Fatalf("list filters: %v, got %+v", err, filters)
	}
	if !filters[0].Enabled {
		t.Fatal("new IS-to-RF filter must default to enabled, as upstream")
	}
	filters[0].Enabled = false
	if err := s.UpdateIGateRfFilter(ctx, &filters[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	filters, err = s.ListIGateRfFilters(ctx)
	if err != nil || len(filters) != 1 {
		t.Fatalf("list after migration: %v, got %+v", err, filters)
	}
	if filters[0].Enabled {
		t.Fatal("migration re-enabled an explicitly disabled filter")
	}
}
