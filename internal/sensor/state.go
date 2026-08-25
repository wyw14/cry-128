package sensor

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu      sync.RWMutex
	samples map[string][]model.SensorSample
	mapping map[string]string
}

func NewState() *State {
	return &State{samples: map[string][]model.SensorSample{}, mapping: map[string]string{}}
}

func (s *State) Map(sensorID, zoneID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mapping[sensorID] = model.NormalizeZone(zoneID)
	for zone := range s.samples {
		if zone == model.NormalizeZone(zoneID) {
			continue
		}
	}
}

func (s *State) Receive(sample model.SensorSample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sample.ZoneID = s.mapping[sample.SensorID]
	s.samples[sample.ZoneID] = append(s.samples[sample.ZoneID], sample)
}

func (s *State) Samples(zoneID string) []model.SensorSample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := append([]model.SensorSample(nil), s.samples[model.NormalizeZone(zoneID)]...)
	return result
}

func (s *State) ResetZone(zoneID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.samples, model.NormalizeZone(zoneID))
}

func (s *State) Sources(zoneID string) map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := map[string]bool{}
	for _, sample := range s.samples[model.NormalizeZone(zoneID)] {
		result[sample.SensorID] = true
	}
	return result
}
