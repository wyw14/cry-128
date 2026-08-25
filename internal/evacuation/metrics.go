package evacuation

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sort"
)

type Summary struct {
	Total     int      `json:"total"`
	Published int      `json:"published"`
	Blocked   int      `json:"blocked"`
	Zones     []string `json:"zones"`
}

func (p *Planner) Summary() Summary {
	values := p.All()
	result := Summary{Total: len(values)}
	seen := map[string]bool{}
	for _, value := range values {
		if value.Published {
			result.Published++
		} else {
			result.Blocked++
		}
		if !seen[value.ZoneID] {
			result.Zones = append(result.Zones, value.ZoneID)
			seen[value.ZoneID] = true
		}
	}
	sort.Strings(result.Zones)
	return result
}

func (p *Planner) PublishedFor(incidentID string) []model.Route {
	values := p.All()
	result := []model.Route{}
	for _, value := range values {
		if value.IncidentID == incidentID && value.Published {
			result = append(result, value)
		}
	}
	return result
}

func (p *Planner) HasDurableProof(incidentID string, generation uint64) bool {
	for _, value := range p.All() {
		if value.IncidentID == incidentID && value.Proof.Generation == generation && value.Proof.Durable && value.Published {
			return true
		}
	}
	return false
}

func (p *Planner) WithdrawIncident(incidentID string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 0
	for id, value := range p.routes {
		if value.IncidentID == incidentID && value.Published {
			value.Published = false
			p.routes[id] = value
			count++
		}
	}
	return count
}
