package door

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu       sync.RWMutex
	doors    map[string]bool
	failures map[string]string
}

func NewState() *State { return &State{doors: map[string]bool{}, failures: map[string]string{}} }

func (s *State) Set(id string, ready bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.doors[id] = ready
	if ready {
		delete(s.failures, id)
	}
}

func (s *State) Fail(id, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.doors[id] = false
	s.failures[id] = reason
}

func (s *State) Ready(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.doors[id] && s.failures[id] == ""
}

func (s *State) AllReady(ids []string) bool {
	for _, id := range ids {
		if !s.Ready(id) {
			return false
		}
	}
	return true
}

func (s *State) Proof(incident model.Incident, ids []string) model.Proof {
	return model.Proof{IncidentID: incident.ID, Generation: incident.Generation, DoorReady: s.AllReady(ids)}
}
