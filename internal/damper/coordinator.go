package damper

import "github.com/wyw14/metrosmoke/internal/model"

type Coordinator struct{ state *State }

func NewCoordinator(state *State) *Coordinator { return &Coordinator{state: state} }

func (c *Coordinator) Begin(incident model.Incident, dampers []string) Scenario {
	return NewScenario(incident, dampers)
}

func (c *Coordinator) Close(id string) string { return c.state.Issue(id) }

func (c *Coordinator) Confirm(id, command string) bool { return c.state.Feedback(id, command, true) }

func (c *Coordinator) Ready(scenario *Scenario) bool { return scenario.MarkReady(c.state) }
