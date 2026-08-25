package zone

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sort"
)

type ZoneSummary struct {
	Zones   int               `json:"zones"`
	Sensors int               `json:"sensors"`
	Windows int               `json:"windows"`
	Mapped  map[string]string `json:"mapped"`
}

func (s *State) Summary() ZoneSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := ZoneSummary{Zones: len(s.zoneSensors), Windows: len(s.smokeWindow), Mapped: map[string]string{}}
	for zoneID, sensors := range s.zoneSensors {
		result.Sensors += len(sensors)
		for sensorID := range sensors {
			result.Mapped[sensorID] = zoneID
		}
	}
	return result
}

func (s *State) Zones() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]string, 0, len(s.zoneSensors))
	for zoneID := range s.zoneSensors {
		result = append(result, zoneID)
	}
	sort.Strings(result)
	return result
}

func (s *State) SensorCount(zoneID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.zoneSensors[model.NormalizeZone(zoneID)])
}

func (s *State) WindowActive(zoneID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.smokeWindow[model.NormalizeZone(zoneID)].samples > 0
}

func (s *State) WindowSamples(zoneID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.smokeWindow[model.NormalizeZone(zoneID)].samples
}
