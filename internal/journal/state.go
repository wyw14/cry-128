package journal

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu        sync.RWMutex
	incidents map[string]model.Incident
	routes    map[string]model.Route
	fans      map[string]model.Fan
	power     model.PowerState
}

func NewState() *State {
	return &State{incidents: map[string]model.Incident{}, routes: map[string]model.Route{}, fans: map[string]model.Fan{}}
}

func (s *State) PutIncident(value model.Incident) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.incidents[value.ID] = value
}

func (s *State) PutRoute(value model.Route) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes[value.ID] = value
}

func (s *State) PutFan(value model.Fan) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fans[value.ID] = value
}

func (s *State) PutPower(value model.PowerState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.power = value
}

func (s *State) Snapshot() model.Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	incidents := make([]model.Incident, 0, len(s.incidents))
	for _, value := range s.incidents {
		incidents = append(incidents, value)
	}
	routes := make([]model.Route, 0, len(s.routes))
	for _, value := range s.routes {
		routes = append(routes, value)
	}
	fans := make([]model.Fan, 0, len(s.fans))
	for _, value := range s.fans {
		fans = append(fans, value)
	}
	return model.Snapshot{Incidents: incidents, Routes: routes, Fans: fans, Power: s.power}
}
