package zone

import (
	"github.com/wyw14/metrosmoke/internal/model"
)

type Coordinator struct{ state *State }

func NewCoordinator(state *State) *Coordinator { return &Coordinator{state: state} }

func (c *Coordinator) Begin(incident model.Incident, direction model.Direction) Plan {
	return c.state.PlanSmoke(incident, direction)
}

func (c *Coordinator) Commit(plan Plan, incident model.Incident) bool {
	return c.state.AcceptPlan(plan, incident)
}

func (c *Coordinator) SensorReady(zoneID string, at int64, clear bool) bool {
	return c.state.RecordSmoke(zoneID, at, clear)
}
