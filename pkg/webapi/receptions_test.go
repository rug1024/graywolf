package webapi

import (
	"testing"
	"time"

	"github.com/chrissnell/graywolf/pkg/stationcache"
)

func TestStationDeltaCarriesIndependentReceptionTrails(t *testing.T) {
	now := time.Now()
	s := testStation("TEST", 51, 7, now)
	s.Positions = append(s.Positions, stationcache.Position{Lat: 51.01, Lon: 7, Timestamp: now.Add(-time.Minute)})
	mesh := s
	mesh.Channel = 3
	mesh.Weather = &stationcache.Weather{Temp: 40, HasTemp: true}
	mesh.Path = []string{"DIGI*"}
	for i := range mesh.Positions {
		mesh.Positions[i].Channel = 3
	}
	stale := mesh
	stale.LastHeard = now.Add(-2 * time.Hour)
	s.Receptions = []stationcache.Station{mesh, stale}
	dto := stationToDTO(s, true, true, map[string]stationcache.LatLon{"DIGI": {Lat: 52, Lon: 8}}, now.Add(-time.Hour))
	if len(dto.Positions) != 1 || len(dto.Receptions) != 1 || len(dto.Receptions[0].Positions) != 2 {
		t.Fatalf("delta lost source history or kept stale origin: %+v", dto)
	}
	if dto.Receptions[0].Weather == nil || len(dto.Receptions[0].PathPositions) != 1 || dto.Receptions[0].Receptions != nil {
		t.Fatalf("incomplete source snapshot: %+v", dto.Receptions[0])
	}
	withoutWeather := stationToDTO(s, true, false, nil, now.Add(-time.Hour))
	if withoutWeather.Receptions[0].Weather != nil {
		t.Fatal("weather=false ignored for reception")
	}
}
