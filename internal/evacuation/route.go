package evacuation

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/journal"
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

var ErrProofNotReady = errors.New("route proof not ready")

type Planner struct {
	mu      sync.RWMutex
	routes  map[string]model.Route
	journal *journal.Store
}

func NewPlanner(store *journal.Store) *Planner {
	return &Planner{routes: map[string]model.Route{}, journal: store}
}

func (p *Planner) Prepare(incident model.Incident) model.Route { return model.NewRoute(incident) }

func (p *Planner) Publish(route model.Route, proof model.Proof, snapshot model.Snapshot) error {
	if proof.IncidentID != route.IncidentID || proof.Generation == 0 || !proof.Complete() {
		return ErrProofNotReady
	}
	route.Proof = proof
	route.Published = true
	if err := journal.CommitRoute(p.journal, route, snapshot); err != nil {
		return err
	}
	p.mu.Lock()
	p.routes[route.ID] = route
	p.mu.Unlock()
	return nil
}

func (p *Planner) Get(id string) (model.Route, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	value, ok := p.routes[id]
	return value, ok
}

func (p *Planner) All() []model.Route {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make([]model.Route, 0, len(p.routes))
	for _, value := range p.routes {
		result = append(result, value)
	}
	return result
}
