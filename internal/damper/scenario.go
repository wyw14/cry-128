package damper

import (
	"github.com/wyw14/metrosmoke/internal/model"
)

type Scenario struct {
	ID         string
	IncidentID string
	Generation uint64
	Dampers    []string
	Ready      bool
}

func NewScenario(incident model.Incident, dampers []string) Scenario {
	return Scenario{ID: model.StableKey("scenario", incident.ID), IncidentID: incident.ID, Generation: incident.Generation, Dampers: append([]string(nil), dampers...)}
}

func (s Scenario) Complete(state *State) bool {
	for _, id := range s.Dampers {
		if !state.IsClosed(id) {
			return false
		}
	}
	return true
}

func (s *Scenario) MarkReady(state *State) bool { s.Ready = s.Complete(state); return s.Ready }
