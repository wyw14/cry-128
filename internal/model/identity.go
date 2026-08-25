package model

import (
	"fmt"
	"github.com/google/uuid"
)

func NewIncident(zone string, generation uint64) Incident {
	now := timeNow()
	return Incident{ID: uuid.NewString(), Generation: generation, ZoneID: NormalizeZone(zone), State: Detected, CreatedAt: now, UpdatedAt: now}
}

func NewRoute(incident Incident) Route {
	return Route{ID: uuid.NewString(), IncidentID: incident.ID, ZoneID: incident.ZoneID, UpdatedAt: timeNow()}
}

func NewCommand(fanID string, incident Incident, direction Direction, powerEpoch, commandEpoch uint64) FanCommand {
	return FanCommand{FanID: fanID, IncidentID: incident.ID, Generation: incident.Generation, Direction: direction, PowerEpoch: powerEpoch, CommandEpoch: commandEpoch}
}

func StableKey(prefix string, id string) string {
	return fmt.Sprintf("%s:%s", prefix, id)
}
