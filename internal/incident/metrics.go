package incident

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sort"
)

type Summary struct {
	Active            int      `json:"active"`
	Closed            int      `json:"closed"`
	HighestGeneration uint64   `json:"highest_generation"`
	Zones             []string `json:"zones"`
}

func (r *Registry) List() []model.Incident {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := make([]model.Incident, 0, len(r.current))
	for _, value := range r.current {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Generation < values[j].Generation })
	return values
}

func (r *Registry) Summary() Summary {
	values := r.List()
	result := Summary{}
	seen := map[string]bool{}
	for _, value := range values {
		if value.State == model.Closed {
			result.Closed++
		} else {
			result.Active++
		}
		if value.Generation > result.HighestGeneration {
			result.HighestGeneration = value.Generation
		}
		if !seen[value.ZoneID] {
			result.Zones = append(result.Zones, value.ZoneID)
			seen[value.ZoneID] = true
		}
	}
	return result
}

func (r *Registry) Generation(zone string) uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.generations[model.NormalizeZone(zone)]
}

func (r *Registry) CanClear(incident model.Incident) bool {
	current, ok := r.Get(incident.ZoneID)
	return ok && current.ID == incident.ID && current.Generation == incident.Generation && current.State != model.Closed
}

func (r *Registry) StateOf(zone string) model.EventState {
	value, ok := r.Get(zone)
	if !ok {
		return model.Closed
	}
	return value.State
}
