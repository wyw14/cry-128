package interlock

import "github.com/wyw14/metrosmoke/internal/model"

type Summary struct {
	Controlled bool   `json:"controlled"`
	Doors      bool   `json:"doors"`
	Fans       bool   `json:"fans"`
	Lights     bool   `json:"lights"`
	Power      bool   `json:"power"`
	Error      string `json:"error,omitempty"`
}

func Summarize(result model.InterlockResult) Summary {
	return Summary{Controlled: Controlled(result), Doors: result.DoorReady, Fans: result.FanReady, Lights: result.LightReady, Power: result.PowerReady, Error: result.Err}
}

func RequiredFailures(result model.InterlockResult) []string {
	failures := []string{}
	if !result.DoorReady {
		failures = append(failures, "doors")
	}
	if !result.FanReady {
		failures = append(failures, "fans")
	}
	if !result.LightReady {
		failures = append(failures, "lights")
	}
	if !result.PowerReady {
		failures = append(failures, "power")
	}
	if result.Err != "" {
		failures = append(failures, result.Err)
	}
	return failures
}

func SameIncident(first, second model.InterlockResult) bool {
	return first.IncidentID == second.IncidentID && first.Generation == second.Generation
}

func EmptyResult(incident model.Incident) model.InterlockResult {
	return model.InterlockResult{IncidentID: incident.ID, Generation: incident.Generation, DoorReady: true, FanReady: true, LightReady: true, PowerReady: true}
}
