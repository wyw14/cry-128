package incident

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/interlock"
	"github.com/wyw14/metrosmoke/internal/journal"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Coordinator struct {
	registry *Registry
	locks    *interlock.Manager
	journal  *journal.Store
}

func NewCoordinator(registry *Registry, locks *interlock.Manager, store *journal.Store) *Coordinator {
	return &Coordinator{registry: registry, locks: locks, journal: store}
}

func (c *Coordinator) Confirm(zone string) (model.Incident, error) {
	incident := c.registry.Open(zone)
	if _, err := c.registry.Transition(incident.ID, model.Confirmed); err != nil {
		return incident, err
	}
	if err := journal.CommitIncident(c.journal, incident); err != nil {
		return incident, err
	}
	return incident, nil
}

func (c *Coordinator) Control(incident model.Incident) (interlock.Result, error) {
	if !c.registry.IsCurrent(incident.ID, incident.Generation, incident.ZoneID) {
		return interlock.Result{}, errors.New("stale incident")
	}
	return c.locks.Control(incident)
}

func (c *Coordinator) Clear(incident model.Incident) bool {
	return c.registry.Retire(incident.ID, incident.Generation, incident.ZoneID)
}
