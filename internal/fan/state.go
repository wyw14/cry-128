package fan

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

var ErrDirectionOwned = errors.New("fan direction owned")
var ErrStaleCommand = errors.New("stale fan command")

type Registry struct {
	mu       sync.Mutex
	fans     map[string]model.Fan
	owners   map[string]string
	commands map[string]model.FanCommand
}

func NewRegistry() *Registry {
	return &Registry{fans: map[string]model.Fan{}, owners: map[string]string{}, commands: map[string]model.FanCommand{}}
}

func (r *Registry) Add(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fans[id] = model.Fan{ID: id, Direction: model.Stopped}
}

func (r *Registry) Get(id string) (model.Fan, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.fans[id]
	return value, ok
}

func (r *Registry) Acquire(id, incidentID string, direction model.Direction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if owner := r.owners[id]; owner != "" && owner != incidentID {
		return ErrDirectionOwned
	}
	r.owners[id] = incidentID
	value := r.fans[id]
	value.Owner = incidentID
	value.Direction = direction
	r.fans[id] = value
	return nil
}

func (r *Registry) Release(id, incidentID string, generation uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.fans[id]
	if !ok || value.Owner != incidentID {
		return false
	}
	delete(r.owners, id)
	value.Owner = ""
	value.Direction = model.Stopped
	value.Running = false
	value.CommandEpoch = generation
	r.fans[id] = value
	return true
}

func (r *Registry) Apply(command model.FanCommand) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.fans[command.FanID]
	if !ok {
		return errors.New("unknown fan")
	}
	if value.CommandEpoch >= command.CommandEpoch {
		return ErrStaleCommand
	}
	if owner := r.owners[command.FanID]; owner != "" && owner != command.IncidentID {
		return ErrDirectionOwned
	}
	r.owners[command.FanID] = command.IncidentID
	r.commands[command.FanID] = command
	value.Owner = command.IncidentID
	value.Direction = command.Direction
	value.PowerEpoch = command.PowerEpoch
	value.CommandEpoch = command.CommandEpoch
	value.Running = command.Direction != model.Stopped
	value.Speed = 100
	r.fans[command.FanID] = value
	return nil
}

func (r *Registry) Command(id string) (model.FanCommand, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.commands[id]
	return v, ok
}
