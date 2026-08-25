package service

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sort"
)

type EquipmentItem struct {
	ID         string         `json:"id"`
	Kind       string         `json:"kind"`
	State      string         `json:"state"`
	Owner      string         `json:"owner,omitempty"`
	Generation uint64         `json:"generation,omitempty"`
	Details    map[string]any `json:"details"`
}

func (r *Runtime) EquipmentItems() []EquipmentItem {
	items := []EquipmentItem{}
	for _, value := range r.Fans.List() {
		items = append(items, fanEquipment(value))
	}
	power := r.Power.Current()
	items = append(items, powerEquipment(power))
	sort.Slice(items, func(i, j int) bool {
		if items[i].Kind == items[j].Kind {
			return items[i].ID < items[j].ID
		}
		return items[i].Kind < items[j].Kind
	})
	return items
}

func fanEquipment(value model.Fan) EquipmentItem {
	return EquipmentItem{ID: value.ID, Kind: "fan", State: model.DirectionLabel(value.Direction), Owner: value.Owner, Generation: value.CommandEpoch, Details: map[string]any{"speed": value.Speed, "power_epoch": value.PowerEpoch, "running": value.Running}}
}

func powerEquipment(value model.PowerState) EquipmentItem {
	state := "ready"
	if value.Error != "" {
		state = "failed"
	} else if !value.Ready {
		state = "switching"
	}
	return EquipmentItem{ID: value.Source, Kind: "power", State: state, Generation: value.Epoch, Details: map[string]any{"error": value.Error}}
}

func (r *Runtime) EquipmentByKind(kind string) []EquipmentItem {
	result := []EquipmentItem{}
	for _, value := range r.EquipmentItems() {
		if value.Kind == kind {
			result = append(result, value)
		}
	}
	return result
}

func (r *Runtime) EquipmentOwners() map[string][]string {
	result := map[string][]string{}
	for _, value := range r.EquipmentItems() {
		if value.Owner != "" {
			result[value.Owner] = append(result[value.Owner], value.ID)
		}
	}
	return result
}

func (r *Runtime) EquipmentStateCounts() map[string]int {
	result := map[string]int{}
	for _, value := range r.EquipmentItems() {
		result[value.State]++
	}
	return result
}

func (r *Runtime) EquipmentReady() bool {
	for _, value := range r.EquipmentItems() {
		if value.State == "failed" || value.State == "switching" {
			return false
		}
	}
	return true
}
