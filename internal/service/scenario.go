package service

import (
	"context"
	"errors"
	"github.com/wyw14/metrosmoke/internal/interlock"
	"github.com/wyw14/metrosmoke/internal/model"
)

type SmokeScenario struct {
	Incident  model.Incident        `json:"incident"`
	FanID     string                `json:"fan_id"`
	Direction model.Direction       `json:"direction"`
	Doors     []string              `json:"doors"`
	Lights    []string              `json:"lights"`
	Result    model.InterlockResult `json:"result"`
}

func (r *Runtime) PrepareScenario(zoneID string, fanID string, direction model.Direction, doors []string, lights []string) (SmokeScenario, error) {
	incident, err := r.StartIncident(zoneID)
	if err != nil {
		return SmokeScenario{}, err
	}
	if fanID == "" {
		return SmokeScenario{}, errors.New("fan is required")
	}
	return SmokeScenario{Incident: incident, FanID: fanID, Direction: direction, Doors: append([]string(nil), doors...), Lights: append([]string(nil), lights...), Result: interlock.EmptyResult(incident)}, nil
}

func (r *Runtime) ActivateScenario(ctx context.Context, scenario *SmokeScenario) error {
	result, err := r.InterlockManager.Control(scenario.Incident)
	if err != nil {
		return err
	}
	scenario.Result = interlock.Merge(scenario.Result, result)
	if !interlock.Controlled(scenario.Result) {
		return errors.New("interlocks not ready")
	}
	if err := r.ApplyFan(ctx, scenario.Incident, scenario.FanID, scenario.Direction); err != nil {
		return err
	}
	r.Doors.Apply(scenario.Doors)
	r.Lighting.Illuminate(scenario.Lights, r.Power.Current().Epoch)
	return nil
}

func (r *Runtime) ScenarioReady(scenario SmokeScenario) bool {
	fanValue, ok := r.Fans.Get(scenario.FanID)
	return ok && fanValue.Owner == scenario.Incident.ID && fanValue.Direction == scenario.Direction && interlock.Controlled(scenario.Result)
}

func (r *Runtime) StopScenario(scenario SmokeScenario) bool {
	return r.FanController.Stop(scenario.FanID, scenario.Incident.ID, scenario.Incident.Generation)
}
