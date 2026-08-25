package fan

import (
	"context"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Coordinator struct {
	registry   *Registry
	controller *Controller
}

func NewCoordinator(registry *Registry, controller *Controller) *Coordinator {
	return &Coordinator{registry: registry, controller: controller}
}

func (c *Coordinator) Plan(fanID string, incident model.Incident, direction model.Direction, powerEpoch uint64, commandEpoch uint64) model.FanCommand {
	return model.NewCommand(fanID, incident, direction, powerEpoch, commandEpoch)
}

func (c *Coordinator) Drive(ctx context.Context, command model.FanCommand) error {
	return c.controller.Start(ctx, command)
}

func (c *Coordinator) Halt(fanID string, incident model.Incident) bool {
	return c.controller.Stop(fanID, incident.ID, incident.Generation)
}

func (c *Coordinator) Current(fanID string) (model.Fan, bool) { return c.registry.Get(fanID) }
