package evacuation

import (
	"github.com/wyw14/metrosmoke/internal/door"
	"github.com/wyw14/metrosmoke/internal/lighting"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Coordinator struct {
	planner *Planner
	doors   *door.Interlock
	lights  *lighting.Controller
}

func NewCoordinator(planner *Planner, doors *door.Interlock, lights *lighting.Controller) *Coordinator {
	return &Coordinator{planner: planner, doors: doors, lights: lights}
}

func (c *Coordinator) Build(incident model.Incident, doorIDs []string, lightIDs []string, powerReady bool, smokeClear bool) (model.Route, model.Proof) {
	route := c.planner.Prepare(incident)
	doorProof := c.doors.Check(incident, doorIDs)
	lightProof := c.lights.Proof(incident, lightIDs)
	proof := model.Proof{IncidentID: incident.ID, Generation: incident.Generation, DoorReady: doorProof.DoorReady, LightReady: lightProof.LightReady, PowerReady: powerReady, SmokeClear: smokeClear, Source: "evacuation"}
	return route, proof
}

func (c *Coordinator) Routes() []model.Route { return c.planner.All() }
