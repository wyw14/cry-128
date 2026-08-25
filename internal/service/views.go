package service

import (
	"github.com/wyw14/metrosmoke/internal/model"
)

func (r *Runtime) OperationsView() model.OperationsView {
	snapshot := r.State.Snapshot()
	components := []model.ComponentHealth{
		model.Health("journal", r.Store.Metrics().Durable, r.Store.Describe()),
		model.Health("incident", true, "generation registry available"),
		model.Health("fan", r.Fans.Summary().Total > 0, "reversible fans registered"),
		model.Health("power", r.Power.Current().Ready, r.Power.Current().Source),
		model.Health("evacuation", true, "route planner available"),
	}
	deepAudit := r.DeepAudit()
	components = append(components, model.Health("deep-audit", deepAudit.Ready, deepAudit.Values["service-readiness"].(string)))
	state := "standby"
	if model.ActiveIncidents(snapshot.Incidents) > 0 {
		state = "active"
	}
	return model.OperationsView{Revision: snapshot.Revision, State: state, Components: components, Incidents: len(snapshot.Incidents), Routes: len(snapshot.Routes), Fans: len(snapshot.Fans)}
}

func (r *Runtime) EquipmentView() map[string]any {
	return map[string]any{"items": r.EquipmentItems(), "fans": r.Fans.List(), "fan_summary": r.Fans.Summary(), "power": r.Power.Current(), "state_counts": r.EquipmentStateCounts()}
}

func (r *Runtime) IncidentView() map[string]any {
	return map[string]any{"items": r.IncidentRegistry.List(), "summary": r.IncidentRegistry.Summary(), "timeline": r.Timeline()}
}

func (r *Runtime) InterlockView() map[string]any {
	return map[string]any{"routes": r.Evacuation.Routes(), "route_summary": r.Evacuation.Routes(), "journal": r.Store.Metrics(), "readiness": r.Readiness()}
}
