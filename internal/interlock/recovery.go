package interlock

import "github.com/wyw14/metrosmoke/internal/model"

type Recovery struct {
	IncidentID string                `json:"incident_id"`
	Generation uint64                `json:"generation"`
	Result     model.InterlockResult `json:"result"`
	Restored   bool                  `json:"restored"`
}

func NewRecovery(incident model.Incident) Recovery {
	return Recovery{IncidentID: incident.ID, Generation: incident.Generation, Result: EmptyResult(incident)}
}

func (r *Recovery) Apply(result model.InterlockResult) bool {
	if result.IncidentID != r.IncidentID || result.Generation != r.Generation {
		return false
	}
	r.Result = Merge(r.Result, result)
	r.Restored = Controlled(r.Result)
	return r.Restored
}

func (r Recovery) Safe() bool {
	return r.Restored && Controlled(r.Result) && len(RequiredFailures(r.Result)) == 0
}

func (r Recovery) Matches(incident model.Incident) bool {
	return r.IncidentID == incident.ID && r.Generation == incident.Generation
}

func (r *Recovery) Reset(incident model.Incident) {
	r.IncidentID = incident.ID
	r.Generation = incident.Generation
	r.Result = EmptyResult(incident)
	r.Restored = false
}
