package sensor

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"time"
)

type Coordinator struct {
	receiver *Receiver
	state    *State
}

func NewCoordinator(state *State, receiver *Receiver) *Coordinator {
	return &Coordinator{receiver: receiver, state: state}
}

func (c *Coordinator) Add(sample model.SensorSample) { c.receiver.Accept(sample) }

func (c *Coordinator) Clear(zoneID string, now timeLike) bool {
	samples := c.state.Samples(zoneID)
	if len(samples) < 3 {
		return false
	}
	previous := samples[0].At
	for _, sample := range samples[1:] {
		if !sample.Online || sample.At.Sub(previous) > 60*timeSecond {
			return false
		}
		previous = sample.At
	}
	return now.Sub(previous) >= 0 && samples[len(samples)-1].Visibility >= 0.8
}

type timeLike interface{ Sub(time.Time) time.Duration }

var timeSecond = time.Second
