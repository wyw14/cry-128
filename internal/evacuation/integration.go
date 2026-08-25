package evacuation

import "github.com/wyw14/metrosmoke/internal/model"

func ReadyForPublish(proof model.Proof) bool { return proof.Complete() }

func SameGeneration(route model.Route, incident model.Incident) bool {
	return route.IncidentID == incident.ID && route.Proof.Generation == incident.Generation
}

func Withdraw(route model.Route) model.Route { route.Published = false; return route }
