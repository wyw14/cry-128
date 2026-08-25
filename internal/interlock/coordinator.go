package interlock

import "github.com/wyw14/metrosmoke/internal/model"

type Coordinator struct {
	manager   *Manager
	decisions map[string]Decision
}

func NewCoordinator(manager *Manager) *Coordinator {
	return &Coordinator{manager: manager, decisions: map[string]Decision{}}
}

func (c *Coordinator) Begin(incident model.Incident) Decision {
	decision := NewDecision(incident)
	c.decisions[incident.ID] = decision
	return decision
}

func (c *Coordinator) Add(incident model.Incident, result model.InterlockResult) (Decision, error) {
	decision, ok := c.decisions[incident.ID]
	if !ok {
		decision = c.Begin(incident)
	}
	if err := decision.Add(result); err != nil {
		return decision, err
	}
	c.decisions[incident.ID] = decision
	return decision, nil
}

func (c *Coordinator) Current(incidentID string) (Decision, bool) {
	value, ok := c.decisions[incidentID]
	return value, ok
}

func (c *Coordinator) Controlled(incidentID string) bool {
	value, ok := c.Current(incidentID)
	return ok && value.Ready()
}

func (c *Coordinator) Failures(incidentID string) []string {
	value, ok := c.Current(incidentID)
	if !ok {
		return []string{"missing decision"}
	}
	return value.Failures()
}
