package power

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"testing"
)

func TestPowerTransferRequiresCurrentFanDirectionProof(t *testing.T) {
	power := model.PowerState{Source: "ups", Epoch: 2, Ready: true}
	stale := model.Fan{ID: "fan-north", Direction: model.Exhaust, Running: true, PowerEpoch: 1}
	if DirectionProof(stale, power, model.Exhaust) {
		t.Fatal("prior power epoch direction proof accepted")
	}
	stale.PowerEpoch = 2
	if !DirectionProof(stale, power, model.Exhaust) {
		t.Fatal("current direction proof rejected")
	}
}
