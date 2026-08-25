package lighting

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu    sync.RWMutex
	lamps map[string]bool
	power map[string]uint64
}

func NewState() *State { return &State{lamps: map[string]bool{}, power: map[string]uint64{}} }

func (s *State) Set(id string, ready bool, epoch uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lamps[id] = ready
	s.power[id] = epoch
}

func (s *State) Ready(id string) bool { s.mu.RLock(); defer s.mu.RUnlock(); return s.lamps[id] }

func (s *State) AllReady(ids []string) bool {
	for _, id := range ids {
		if !s.Ready(id) {
			return false
		}
	}
	return true
}

func (s *State) Proof(incident model.Incident, ids []string) model.Proof {
	return model.Proof{IncidentID: incident.ID, Generation: incident.Generation, LightReady: s.AllReady(ids), Source: "lighting"}
}
