package zone

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu          sync.RWMutex
	zoneSensors map[string]map[string]bool
	smokeWindow map[string]timeWindow
}

type timeWindow struct {
	started int64
	last    int64
	samples int
}

func NewState() *State {
	return &State{zoneSensors: map[string]map[string]bool{}, smokeWindow: map[string]timeWindow{}}
}

func (s *State) AttachSensor(zoneID, sensorID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	zoneID = model.NormalizeZone(zoneID)
	if s.zoneSensors[zoneID] == nil {
		s.zoneSensors[zoneID] = map[string]bool{}
	}
	s.zoneSensors[zoneID][sensorID] = true
}

func (s *State) DetachSensor(zoneID, sensorID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sensors := s.zoneSensors[model.NormalizeZone(zoneID)]; sensors != nil {
		delete(sensors, sensorID)
	}
}

func (s *State) HasSensor(zoneID, sensorID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.zoneSensors[model.NormalizeZone(zoneID)][sensorID]
}

func (s *State) RecordSmoke(zoneID string, at int64, clear bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	zoneID = model.NormalizeZone(zoneID)
	window := s.smokeWindow[zoneID]
	if !clear || (window.last != 0 && at-window.last > 60) {
		window = timeWindow{}
	}
	if window.started == 0 {
		window.started = at
	}
	window.last = at
	window.samples++
	s.smokeWindow[zoneID] = window
	return window.samples >= 3 && window.last-window.started >= 30
}

func (s *State) ClearWindow(zoneID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.smokeWindow, model.NormalizeZone(zoneID))
}
