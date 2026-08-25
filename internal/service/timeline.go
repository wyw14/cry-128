package service

import (
	"github.com/wyw14/metrosmoke/internal/journal"
	"github.com/wyw14/metrosmoke/internal/model"
	"sort"
	"time"
)

type TimelineItem struct {
	ID         string         `json:"id"`
	Kind       string         `json:"kind"`
	IncidentID string         `json:"incident_id,omitempty"`
	Generation uint64         `json:"generation,omitempty"`
	ZoneID     string         `json:"zone_id,omitempty"`
	State      string         `json:"state"`
	At         time.Time      `json:"at"`
	Detail     map[string]any `json:"detail"`
}

func (r *Runtime) Timeline() []TimelineItem {
	items := []TimelineItem{}
	for _, entry := range r.Store.Entries() {
		items = append(items, timelineEntry(entry))
	}
	sort.Slice(items, func(i, j int) bool { return items[i].At.Before(items[j].At) })
	return items
}

func timelineEntry(entry journal.Entry) TimelineItem {
	item := TimelineItem{ID: entry.ID, Kind: entry.Kind, Detail: map[string]any{}}
	if entry.Incident != nil {
		item.IncidentID = entry.Incident.ID
		item.Generation = entry.Incident.Generation
		item.ZoneID = entry.Incident.ZoneID
		item.State = string(entry.Incident.State)
		item.At = entry.Incident.UpdatedAt
	}
	if entry.Route != nil {
		item.IncidentID = entry.Route.IncidentID
		item.ZoneID = entry.Route.ZoneID
		item.State = routeState(*entry.Route)
		item.At = entry.Route.UpdatedAt
		item.Detail["route_id"] = entry.Route.ID
		item.Detail["published"] = entry.Route.Published
	}
	if entry.Fan != nil {
		item.IncidentID = entry.Fan.Owner
		item.Generation = entry.Fan.CommandEpoch
		item.State = fanState(*entry.Fan)
		item.Detail["fan_id"] = entry.Fan.ID
		item.Detail["direction"] = entry.Fan.Direction
		item.Detail["speed"] = entry.Fan.Speed
	}
	if entry.Power != nil {
		item.Generation = entry.Power.Epoch
		item.State = powerState(*entry.Power)
		item.Detail["source"] = entry.Power.Source
		item.Detail["ready"] = entry.Power.Ready
		item.Detail["error"] = entry.Power.Error
	}
	return item
}

func routeState(route model.Route) string {
	if route.Published {
		return "published"
	}
	return "blocked"
}

func fanState(fan model.Fan) string {
	if !fan.Running {
		return "stopped"
	}
	return string(fan.Direction)
}

func powerState(power model.PowerState) string {
	if power.Error != "" {
		return "failed"
	}
	if power.Ready {
		return "ready"
	}
	return "switching"
}

func (r *Runtime) TimelineForIncident(id string) []TimelineItem {
	result := []TimelineItem{}
	for _, item := range r.Timeline() {
		if item.IncidentID == id {
			result = append(result, item)
		}
	}
	return result
}

func (r *Runtime) LatestTimelineItem() (TimelineItem, bool) {
	values := r.Timeline()
	if len(values) == 0 {
		return TimelineItem{}, false
	}
	return values[len(values)-1], true
}

func (r *Runtime) TimelineKinds() map[string]int {
	result := map[string]int{}
	for _, item := range r.Timeline() {
		result[item.Kind]++
	}
	return result
}

func (r *Runtime) TimelineGeneration(id string, generation uint64) []TimelineItem {
	result := []TimelineItem{}
	for _, item := range r.TimelineForIncident(id) {
		if item.Generation == generation {
			result = append(result, item)
		}
	}
	return result
}
