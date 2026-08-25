package model

import (
	"encoding/json"
	"sort"
)

type ComponentHealth struct {
	Name   string `json:"name"`
	Ready  bool   `json:"ready"`
	Detail string `json:"detail"`
}

type OperationsView struct {
	Revision   string            `json:"revision"`
	State      string            `json:"state"`
	Components []ComponentHealth `json:"components"`
	Incidents  int               `json:"incidents"`
	Routes     int               `json:"routes"`
	Fans       int               `json:"fans"`
}

func Encode(value any) ([]byte, error) { return json.Marshal(value) }

func CloneIncident(value Incident) Incident { return value }

func CloneRoute(value Route) Route { return value }

func CloneFan(value Fan) Fan { return value }

func SortIncidents(values []Incident) []Incident {
	result := append([]Incident(nil), values...)
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.Before(result[j].UpdatedAt) })
	return result
}

func SortRoutes(values []Route) []Route {
	result := append([]Route(nil), values...)
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.Before(result[j].UpdatedAt) })
	return result
}

func ActiveIncidents(values []Incident) int {
	total := 0
	for _, value := range values {
		if value.State != Closed {
			total++
		}
	}
	return total
}

func PublishedRoutes(values []Route) int {
	total := 0
	for _, value := range values {
		if value.Published {
			total++
		}
	}
	return total
}

func RunningFans(values []Fan) int {
	total := 0
	for _, value := range values {
		if value.Running {
			total++
		}
	}
	return total
}

func StateLabel(value EventState) string {
	switch value {
	case Detected, Confirmed:
		return "alarm"
	case Controlling:
		return "control"
	case Evacuating:
		return "evacuation"
	case Clearing:
		return "clearing"
	case Closed:
		return "closed"
	default:
		return "unknown"
	}
}

func DirectionLabel(value Direction) string {
	switch value {
	case Supply:
		return "supply"
	case Exhaust:
		return "exhaust"
	case Stopped:
		return "stopped"
	default:
		return "unknown"
	}
}

func Health(name string, ready bool, detail string) ComponentHealth {
	return ComponentHealth{Name: name, Ready: ready, Detail: detail}
}
