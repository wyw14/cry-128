package incident

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

var ErrUnknownIncident = errors.New("unknown incident")

type Registry struct {
	mu          sync.RWMutex
	current     map[string]model.Incident
	generations map[string]uint64
}

func NewRegistry() *Registry {
	return &Registry{current: map[string]model.Incident{}, generations: map[string]uint64{}}
}

func (r *Registry) Open(zone string) model.Incident {
	r.mu.Lock()
	defer r.mu.Unlock()
	zone = model.NormalizeZone(zone)
	r.generations[zone]++
	value := model.NewIncident(zone, r.generations[zone])
	r.current[zone] = value
	return value
}

func (r *Registry) Get(zone string) (model.Incident, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.current[model.NormalizeZone(zone)]
	return value, ok
}

func (r *Registry) Transition(id string, state model.EventState) (model.Incident, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for zone, value := range r.current {
		if value.ID != id {
			continue
		}
		if !model.NextState(value.State, state) {
			return value, errors.New("invalid incident transition")
		}
		value.State = state
		value.UpdatedAt = modelTime()
		r.current[zone] = value
		return value, nil
	}
	return model.Incident{}, ErrUnknownIncident
}

func (r *Registry) IsCurrent(id string, generation uint64, zone string) bool {
	value, ok := r.Get(zone)
	return ok && value.ID == id && value.Generation == generation
}

func (r *Registry) Retire(id string, generation uint64, zone string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.current[model.NormalizeZone(zone)]
	if !ok || value.ID != id || value.Generation != generation {
		return false
	}
	value.State = model.Closed
	value.UpdatedAt = modelTime()
	r.current[model.NormalizeZone(zone)] = value
	return true
}
