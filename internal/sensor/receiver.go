package sensor

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"time"
)

type Receiver struct{ state *State }

func NewReceiver(state *State) *Receiver { return &Receiver{state: state} }

func (r *Receiver) Map(sensorID, zoneID string) { r.state.Map(sensorID, zoneID) }

func (r *Receiver) Accept(sample model.SensorSample) {
	if sample.At.IsZero() {
		sample.At = time.Now()
	}
	r.state.Receive(sample)
}

func (r *Receiver) ClearEvidence(zoneID string) { r.state.ResetZone(zoneID) }
