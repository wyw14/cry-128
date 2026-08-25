package service

import (
	"testing"
)

func TestRecoveryLoadsFireLatchBeforeNormalVentilation(t *testing.T) {
	runtime := NewRuntime("")
	plan := runtime.PlanRecovery()
	if !plan.LatchBeforeScheduler() {
		t.Fatalf("steps=%v", plan.Steps)
	}
	if plan.NormalVentilationAllowed {
		t.Fatal("normal scheduler enabled before replay")
	}
}
