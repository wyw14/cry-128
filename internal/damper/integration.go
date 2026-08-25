package damper

import "github.com/wyw14/metrosmoke/internal/model"

func Evidence(scenario Scenario) model.Proof {
	return model.Proof{IncidentID: scenario.IncidentID, Generation: scenario.Generation, DoorReady: scenario.Ready}
}

func Retry(state *State, damperID string) string { return state.Issue(damperID) }
