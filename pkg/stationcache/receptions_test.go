package stationcache

import (
	"testing"
	"time"
)

func TestReceptionSnapshotsSeparateStaticChannels(t *testing.T) {
	c := newTestCache(t)
	mesh := stationEntry("stn:TEST-1", "TEST-1", 51, 7)
	mesh.Channel = 3
	mesh.Weather = &Weather{Temp: 40, HasTemp: true}
	mesh.Path = []string{"MESH*"}
	vhf := mesh
	vhf.Channel, vhf.Hops, vhf.Path, vhf.Weather = 1, 1, []string{"VHF*"}, nil
	vhf.Timestamp = mesh.Timestamp.Add(time.Second)
	c.Update([]CacheEntry{mesh, vhf})
	bbox := BBox{0, -180, 90, 180}
	got := c.QueryBBox(bbox, time.Hour)
	if len(got) != 1 || len(got[0].Positions) != 1 || len(got[0].Receptions) != 2 {
		t.Fatalf("expected one compacted station and two reception histories: %+v", got)
	}
	for i := range got[0].Receptions {
		view := &got[0].Receptions[i]
		if view.Channel == 3 {
			if view.Weather == nil || !view.LastDirectHeard.Equal(mesh.Timestamp) || view.Positions[0].Channel != 3 {
				t.Fatalf("MeshCom state lost: %+v", view)
			}
			view.Weather.Temp = -99
			view.Path[0] = "MUTATED"
			view.Positions[0].Path[0] = "MUTATED"
		} else if view.Weather != nil || !view.LastDirectHeard.IsZero() {
			t.Fatalf("weather/direct reception leaked between channels: %+v", view)
		}
	}
	for _, view := range c.QueryBBox(bbox, time.Hour)[0].Receptions {
		if view.Channel == 3 && (view.Weather.Temp != 40 || view.Path[0] != "MESH*" || view.Positions[0].Path[0] != "MESH*") {
			t.Fatalf("snapshot mutation reached cache: %+v", view)
		}
	}
}

func TestReceptionTrailsStaySeparateAndRetainViewportMembership(t *testing.T) {
	c := newTestCache(t)
	base := time.Now().Add(-time.Minute)
	mesh := stationEntry("stn:TEST-1", "TEST-1", 51, 7)
	mesh.Channel, mesh.Timestamp = 3, base
	c.Update([]CacheEntry{mesh})
	// Enough movement on another channel to evict the MeshCom fix from the
	// aggregate trail. The independently retained fix must remain queryable.
	for i := 0; i < MaxTrailLen+1; i++ {
		vhf := mesh
		vhf.Channel, vhf.Lat = 1, 40+float64(i)/1000
		vhf.Timestamp = base.Add(time.Duration(i+1) * time.Millisecond)
		c.Update([]CacheEntry{vhf})
	}
	got := c.QueryBBox(BBox{50, 6, 52, 8}, time.Hour)
	if len(got) != 1 || len(got[0].Receptions) != 1 || got[0].Receptions[0].Channel != 3 {
		t.Fatalf("alternate source lost from viewport: %+v", got)
	}
	got = c.QueryBBox(BBox{0, -180, 90, 180}, time.Hour)
	for _, view := range got[0].Receptions {
		for _, point := range view.Positions {
			if point.Channel != view.Channel {
				t.Fatalf("mixed-channel trail: %+v", view)
			}
		}
	}
}

func TestGatedAndOutOfOrderCopiesDoNotAdvanceDirectHeard(t *testing.T) {
	c := newTestCache(t)
	direct := stationEntry("stn:TEST", "TEST", 51, 7)
	gated := direct
	gated.Gated, gated.Timestamp = true, direct.Timestamp.Add(time.Second)
	older := direct
	older.Timestamp = direct.Timestamp.Add(-time.Second)
	c.Update([]CacheEntry{direct, gated, older})
	got := c.QueryBBox(BBox{0, -180, 90, 180}, time.Hour)[0]
	if !got.LastDirectHeard.Equal(direct.Timestamp) {
		t.Fatalf("direct timestamp moved: %v", got.LastDirectHeard)
	}
	for _, view := range got.Receptions {
		if view.Gated && !view.LastDirectHeard.IsZero() {
			t.Fatalf("gated origin classified as direct: %+v", view)
		}
	}
}
