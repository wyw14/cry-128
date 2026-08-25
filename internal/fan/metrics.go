package fan

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sort"
)

type Summary struct {
	Total      int            `json:"total"`
	Running    int            `json:"running"`
	Owned      int            `json:"owned"`
	Directions map[string]int `json:"directions"`
}

func (r *Registry) List() []model.Fan {
	r.mu.Lock()
	defer r.mu.Unlock()
	values := make([]model.Fan, 0, len(r.fans))
	for _, value := range r.fans {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (r *Registry) Summary() Summary {
	values := r.List()
	result := Summary{Total: len(values), Directions: map[string]int{}}
	for _, value := range values {
		if value.Running {
			result.Running++
		}
		if value.Owner != "" {
			result.Owned++
		}
		result.Directions[string(value.Direction)]++
	}
	return result
}

func (r *Registry) OwnedBy(incidentID string) []string {
	values := r.List()
	result := []string{}
	for _, value := range values {
		if value.Owner == incidentID {
			result = append(result, value.ID)
		}
	}
	return result
}

func (r *Registry) Ready(id string, direction model.Direction, epoch uint64) bool {
	value, ok := r.Get(id)
	return ok && DirectionReady(value, direction, epoch)
}

func (r *Registry) ResetAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, value := range r.fans {
		value.Direction = model.Stopped
		value.Owner = ""
		value.Running = false
		r.fans[id] = value
	}
	r.owners = map[string]string{}
}
