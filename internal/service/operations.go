package service

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/wyw14/metrosmoke/internal/model"
	"time"
)

type Operation struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	IncidentID string          `json:"incident_id"`
	Generation uint64          `json:"generation"`
	ZoneID     string          `json:"zone_id"`
	Status     string          `json:"status"`
	StartedAt  time.Time       `json:"started_at"`
	FinishedAt time.Time       `json:"finished_at,omitempty"`
	Error      string          `json:"error,omitempty"`
	Steps      []OperationStep `json:"steps"`
}

type OperationStep struct {
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
	Detail     string    `json:"detail"`
}

func NewOperation(kind string, incident model.Incident) Operation {
	return Operation{ID: uuid.NewString(), Kind: kind, IncidentID: incident.ID, Generation: incident.Generation, ZoneID: incident.ZoneID, Status: "running", StartedAt: time.Now()}
}

func (o *Operation) BeginStep(name string) int {
	o.Steps = append(o.Steps, OperationStep{Name: name, Status: "running", StartedAt: time.Now()})
	return len(o.Steps) - 1
}

func (o *Operation) CompleteStep(index int, detail string) {
	if index < 0 || index >= len(o.Steps) {
		return
	}
	o.Steps[index].Status = "complete"
	o.Steps[index].Detail = detail
	o.Steps[index].FinishedAt = time.Now()
}

func (o *Operation) FailStep(index int, err error) {
	if index >= 0 && index < len(o.Steps) {
		o.Steps[index].Status = "failed"
		o.Steps[index].FinishedAt = time.Now()
		if err != nil {
			o.Steps[index].Detail = err.Error()
		}
	}
	o.Status = "failed"
	if err != nil {
		o.Error = err.Error()
	}
	o.FinishedAt = time.Now()
}

func (o *Operation) Complete() { o.Status = "complete"; o.FinishedAt = time.Now() }

func (o Operation) Successful() bool {
	if o.Status != "complete" || o.Error != "" {
		return false
	}
	for _, step := range o.Steps {
		if step.Status != "complete" {
			return false
		}
	}
	return true
}

func (o Operation) CurrentStep() string {
	for index := len(o.Steps) - 1; index >= 0; index-- {
		if o.Steps[index].Status == "running" {
			return o.Steps[index].Name
		}
	}
	return ""
}

func (r *Runtime) ExecuteSmokeControl(ctx context.Context, scenario *SmokeScenario) (Operation, error) {
	operation := NewOperation("smoke-control", scenario.Incident)
	interlockStep := operation.BeginStep("verify-interlocks")
	result, err := r.InterlockManager.Control(scenario.Incident)
	if err != nil {
		operation.FailStep(interlockStep, err)
		return operation, err
	}
	scenario.Result = result
	if !r.InterlockManager.Healthy(result) {
		err = errors.New("required interlock failed")
		operation.FailStep(interlockStep, err)
		return operation, err
	}
	operation.CompleteStep(interlockStep, "interlocks ready")
	fanStep := operation.BeginStep("start-fan")
	if err = r.ApplyFan(ctx, scenario.Incident, scenario.FanID, scenario.Direction); err != nil {
		operation.FailStep(fanStep, err)
		return operation, err
	}
	operation.CompleteStep(fanStep, "fan command accepted")
	doorStep := operation.BeginStep("secure-doors")
	r.Doors.Apply(scenario.Doors)
	operation.CompleteStep(doorStep, "doors secured")
	lightStep := operation.BeginStep("illuminate-route")
	r.Lighting.Illuminate(scenario.Lights, r.Power.Current().Epoch)
	operation.CompleteStep(lightStep, "lighting ready")
	operation.Complete()
	return operation, nil
}

func (r *Runtime) CancelOperation(operation *Operation, incident model.Incident) bool {
	if operation.IncidentID != incident.ID || operation.Generation != incident.Generation {
		return false
	}
	operation.Status = "cancelled"
	operation.FinishedAt = time.Now()
	return true
}
