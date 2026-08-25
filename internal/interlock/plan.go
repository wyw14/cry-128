package interlock

import (
	"github.com/wyw14/metrosmoke/internal/fan"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Plan struct {
	Incident     model.Incident
	FanID        string
	Direction    model.Direction
	PowerEpoch   uint64
	CommandEpoch uint64
}

func NewPlan(incident model.Incident, fanID string, direction model.Direction, powerEpoch, commandEpoch uint64) Plan {
	return Plan{Incident: incident, FanID: fanID, Direction: direction, PowerEpoch: powerEpoch, CommandEpoch: commandEpoch}
}

func (p Plan) Command() model.FanCommand {
	return model.NewCommand(p.FanID, p.Incident, p.Direction, p.PowerEpoch, p.CommandEpoch)
}

func (p Plan) DirectionReady(value model.Fan) bool {
	return fan.DirectionReady(value, p.Direction, p.PowerEpoch)
}
