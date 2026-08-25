package service

import (
	"github.com/wyw14/metrosmoke/internal/fan"
	"github.com/wyw14/metrosmoke/internal/incident"
)

func (r *Runtime) RestoreControllers() []string {
	recovered := incident.Recover(r.Store, r.IncidentRegistry)
	fan.Restore(r.Fans, r.State.Snapshot())
	result := make([]string, 0, len(recovered))
	for _, value := range recovered {
		result = append(result, value.ID)
	}
	return result
}

func (r *Runtime) CurrentState() map[string]any {
	snapshot := r.State.Snapshot()
	return map[string]any{"incidents": snapshot.Incidents, "routes": snapshot.Routes, "fans": snapshot.Fans, "power": snapshot.Power}
}
