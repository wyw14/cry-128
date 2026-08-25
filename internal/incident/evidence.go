package incident

import "github.com/wyw14/metrosmoke/internal/model"

type Evidence struct {
	SourceID    string `json:"source_id"`
	DerivedFrom string `json:"derived_from,omitempty"`
	Kind        string `json:"kind"`
	IncidentID  string `json:"incident_id"`
	Generation  uint64 `json:"generation"`
	Active      bool   `json:"active"`
}

func Independent(values []Evidence) []Evidence {
	result := []Evidence{}
	seen := map[string]bool{}
	for _, value := range values {
		key := value.SourceID
		if value.DerivedFrom != "" {
			key = value.DerivedFrom
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, value)
	}
	return result
}

func ConfirmedBy(values []Evidence, incident model.Incident, minimum int) bool {
	matching := []Evidence{}
	for _, value := range values {
		if value.Active && value.IncidentID == incident.ID && value.Generation == incident.Generation {
			matching = append(matching, value)
		}
	}
	return len(Independent(matching)) >= minimum
}

func NewEvidence(sourceID, derivedFrom, kind string, incident model.Incident) Evidence {
	return Evidence{SourceID: sourceID, DerivedFrom: derivedFrom, Kind: kind, IncidentID: incident.ID, Generation: incident.Generation, Active: true}
}

func RetireEvidence(values []Evidence, incident model.Incident) []Evidence {
	result := append([]Evidence(nil), values...)
	for index := range result {
		if result[index].IncidentID == incident.ID && result[index].Generation == incident.Generation {
			result[index].Active = false
		}
	}
	return result
}

func EvidenceSources(values []Evidence) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, value := range Independent(values) {
		if !seen[value.SourceID] {
			result = append(result, value.SourceID)
			seen[value.SourceID] = true
		}
	}
	return result
}
