package interlock

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/damper"
	"github.com/wyw14/metrosmoke/internal/door"
	"github.com/wyw14/metrosmoke/internal/fan"
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type Manager struct {
	mu      sync.Mutex
	fans    *fan.Registry
	doors   *door.Interlock
	dampers *damper.Coordinator
}

func NewManager(fans *fan.Registry, doors *door.Interlock, dampers *damper.Coordinator) *Manager {
	return &Manager{fans: fans, doors: doors, dampers: dampers}
}

type Result = model.InterlockResult

func (m *Manager) Control(incident model.Incident) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !incident.Valid() {
		return Result{}, errors.New("invalid incident")
	}
	result := Result{IncidentID: incident.ID, Generation: incident.Generation, DoorReady: true, FanReady: true, LightReady: true, PowerReady: true}
	if !m.fansReady(incident) {
		result.FanReady = false
		result.Err = "fan unavailable"
	}
	return result, nil
}

func (m *Manager) fansReady(incident model.Incident) bool {
	for _, id := range []string{"fan-north", "fan-south"} {
		value, ok := m.fans.Get(id)
		if !ok || (value.Owner != "" && value.Owner != incident.ID) {
			return false
		}
	}
	return true
}

func (m *Manager) Aggregate(result Result, next Result) Result {
	result.DoorReady = result.DoorReady && next.DoorReady
	result.FanReady = result.FanReady && next.FanReady
	result.LightReady = result.LightReady && next.LightReady
	result.PowerReady = result.PowerReady && next.PowerReady
	if result.Err == "" {
		result.Err = next.Err
	}
	return result
}

func (m *Manager) Healthy(result Result) bool {
	return result.DoorReady && result.FanReady && result.LightReady && result.PowerReady && result.Err == ""
}
