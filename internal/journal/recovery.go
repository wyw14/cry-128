package journal

import "github.com/wyw14/metrosmoke/internal/model"

type RecoverySummary struct {
	Incidents      int    `json:"incidents"`
	Routes         int    `json:"routes"`
	Fans           int    `json:"fans"`
	RejectedRoutes int    `json:"rejected_routes"`
	Revision       string `json:"revision"`
}

func RecoverSnapshot(snapshot model.Snapshot) (model.Snapshot, RecoverySummary) {
	result := model.Snapshot{Power: snapshot.Power, Revision: snapshot.Revision}
	summary := RecoverySummary{Revision: snapshot.Revision}
	for _, incident := range snapshot.Incidents {
		if incident.Valid() {
			result.Incidents = append(result.Incidents, incident)
			summary.Incidents++
		}
	}
	for _, route := range snapshot.Routes {
		if route.Published && !route.Proof.Complete() {
			summary.RejectedRoutes++
			continue
		}
		result.Routes = append(result.Routes, route)
		summary.Routes++
	}
	for _, fan := range snapshot.Fans {
		if fan.ID != "" {
			result.Fans = append(result.Fans, fan)
			summary.Fans++
		}
	}
	return result, summary
}

func RecoverableRoute(route model.Route) bool { return !route.Published || route.Proof.Complete() }

func RecoverableFan(fan model.Fan, power model.PowerState) bool {
	return fan.ID != "" && (!fan.Running || fan.PowerEpoch == power.Epoch)
}

func RecoveryClean(summary RecoverySummary) bool {
	return summary.RejectedRoutes == 0 && summary.Revision != ""
}
