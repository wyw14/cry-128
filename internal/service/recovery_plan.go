package service

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/fan"
	"github.com/wyw14/metrosmoke/internal/incident"
	"github.com/wyw14/metrosmoke/internal/model"
)

type RecoveryPlan struct {
	Snapshot                 model.Snapshot `json:"snapshot"`
	FireLatchLoaded          bool           `json:"fire_latch_loaded"`
	FansLoaded               bool           `json:"fans_loaded"`
	NormalVentilationAllowed bool           `json:"normal_ventilation_allowed"`
	Steps                    []string       `json:"steps"`
}

func (r *Runtime) PlanRecovery() RecoveryPlan {
	snapshot := r.Store.Snapshot()
	return RecoveryPlan{Snapshot: snapshot, Steps: []string{"enable_scheduler", "replay_journal", "restore_fans", "load_fire_latch"}}
}

func (r *Runtime) ApplyRecovery(plan *RecoveryPlan) error {
	if err := r.Store.Replay(); err != nil {
		return err
	}
	recovered := incident.Recover(r.Store, r.IncidentRegistry)
	plan.FireLatchLoaded = true
	fan.Restore(r.Fans, plan.Snapshot)
	plan.FansLoaded = true
	plan.NormalVentilationAllowed = len(recovered) == 0
	return nil
}

func (p RecoveryPlan) ValidOrder() bool {
	return p.FireLatchLoaded && p.FansLoaded && (!p.NormalVentilationAllowed || model.ActiveIncidents(p.Snapshot.Incidents) == 0)
}

func (p RecoveryPlan) Validate() error {
	if !p.FireLatchLoaded {
		return errors.New("fire latch not loaded")
	}
	if !p.FansLoaded {
		return errors.New("fans not restored")
	}
	if p.NormalVentilationAllowed && model.ActiveIncidents(p.Snapshot.Incidents) > 0 {
		return errors.New("normal ventilation enabled during fire recovery")
	}
	return nil
}

func (p RecoveryPlan) StepIndex(name string) int {
	for index, value := range p.Steps {
		if value == name {
			return index
		}
	}
	return -1
}

func (p RecoveryPlan) LatchBeforeScheduler() bool {
	latch := p.StepIndex("load_fire_latch")
	scheduler := p.StepIndex("enable_scheduler")
	return latch >= 0 && scheduler >= 0 && latch < scheduler
}
