package incident

import "github.com/wyw14/metrosmoke/internal/model"

func SameGeneration(first, second model.Incident) bool {
	return first.ID == second.ID && first.Generation == second.Generation && first.ZoneID == second.ZoneID
}

func CanApply(current, command model.Incident) bool {
	return SameGeneration(current, command) && current.State != model.Closed
}

func PreserveCurrent(current, candidate model.Incident) model.Incident {
	if candidate.Generation < current.Generation {
		return current
	}
	if candidate.Generation == current.Generation && candidate.ID != current.ID {
		return current
	}
	return candidate
}

func ClearAllowed(registry *Registry, incident model.Incident) bool {
	return registry.IsCurrent(incident.ID, incident.Generation, incident.ZoneID) && registry.CanClear(incident)
}

func Recoverable(value model.Incident) bool { return value.Valid() && value.State != model.Closed }
