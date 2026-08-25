package interlock

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Decision struct {
	IncidentID string                  `json:"incident_id"`
	Generation uint64                  `json:"generation"`
	Results    []model.InterlockResult `json:"results"`
	Final      model.InterlockResult   `json:"final"`
	Controlled bool                    `json:"controlled"`
}

func NewDecision(incident model.Incident) Decision {
	empty := EmptyResult(incident)
	return Decision{IncidentID: incident.ID, Generation: incident.Generation, Final: empty}
}

func (d *Decision) Add(result model.InterlockResult) error {
	if result.IncidentID != d.IncidentID || result.Generation != d.Generation {
		return errors.New("interlock result generation mismatch")
	}
	d.Results = append(d.Results, result)
	d.Final = Merge(d.Final, result)
	d.Controlled = Controlled(d.Final)
	return nil
}

func (d Decision) Failures() []string { return RequiredFailures(d.Final) }

func (d Decision) Ready() bool { return d.Controlled && len(d.Failures()) == 0 }

func (d Decision) ResultCount() int { return len(d.Results) }

func (d Decision) PreserveFailure() bool {
	for _, result := range d.Results {
		if result.Err != "" && d.Final.Err == "" {
			return false
		}
	}
	return true
}

func (d Decision) SameGeneration() bool {
	for _, result := range d.Results {
		if result.IncidentID != d.IncidentID || result.Generation != d.Generation {
			return false
		}
	}
	return true
}
