package power

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"testing"
)

func TestEvacuationReadinessPreservesUPSTransferFailure(t *testing.T) {
	power := model.PowerState{Source: "ups", Epoch: 2, Ready: false, Error: "transfer timeout"}
	result := model.InterlockResult{IncidentID: "incident", Generation: 1, DoorReady: true, FanReady: true, LightReady: true, PowerReady: true}
	merged := PreserveFailure(power, result)
	if merged.PowerReady || merged.Err != "transfer timeout" {
		t.Fatalf("power failure was hidden: %+v", merged)
	}
	if RouteReady(power, model.Proof{LightReady: true}) {
		t.Fatal("route became ready on residual lighting")
	}
}
