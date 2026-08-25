package zone

import (
	"github.com/wyw14/metrosmoke/internal/model"
)

type Plan struct {
	ZoneID     string
	IncidentID string
	Generation uint64
	Direction  model.Direction
}

func (s *State) PlanSmoke(incident model.Incident, direction model.Direction) Plan {
	return Plan{ZoneID: incident.ZoneID, IncidentID: incident.ID, Generation: incident.Generation, Direction: direction}
}

func (s *State) AcceptPlan(plan Plan, incident model.Incident) bool {
	return plan.ZoneID == incident.ZoneID && plan.IncidentID == incident.ID && plan.Generation == incident.Generation
}

func (s *State) Remap(sensorID, fromZone, toZone string) {
	s.DetachSensor(fromZone, sensorID)
	s.AttachSensor(toZone, sensorID)
	s.ClearWindow(toZone)
}
