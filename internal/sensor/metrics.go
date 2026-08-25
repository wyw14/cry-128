package sensor

import "github.com/wyw14/metrosmoke/internal/model"

type Summary struct {
	Sensors int            `json:"sensors"`
	Samples int            `json:"samples"`
	Online  int            `json:"online"`
	Zones   map[string]int `json:"zones"`
}

func (s *State) Summary() Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := Summary{Sensors: len(s.mapping), Zones: map[string]int{}}
	for zoneID, values := range s.samples {
		result.Zones[zoneID] += len(values)
		result.Samples += len(values)
		for _, sample := range values {
			if sample.Online {
				result.Online++
			}
		}
	}
	return result
}

func (s *State) Latest(zoneID string) (model.SensorSample, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := s.samples[model.NormalizeZone(zoneID)]
	if len(values) == 0 {
		return model.SensorSample{}, false
	}
	return values[len(values)-1], true
}

func (s *State) SensorIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []string{}
	for id := range s.mapping {
		result = append(result, id)
	}
	return result
}

func (s *State) IndependentSources(zoneID string) int { return len(s.Sources(zoneID)) }
