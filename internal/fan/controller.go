package fan

import (
	"context"
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type Controller struct {
	registry *Registry
	mu       sync.Mutex
	workers  map[string]context.CancelFunc
	retired  map[string]uint64
}

func NewController(registry *Registry) *Controller {
	return &Controller{registry: registry, workers: map[string]context.CancelFunc{}, retired: map[string]uint64{}}
}

func (c *Controller) Start(ctx context.Context, command model.FanCommand) error {
	c.mu.Lock()
	if stop := c.workers[command.FanID]; stop != nil {
		stop()
		c.retired[command.FanID]++
	}
	workerCtx, cancel := context.WithCancel(ctx)
	c.workers[command.FanID] = cancel
	c.mu.Unlock()
	if err := c.registry.Apply(command); err != nil {
		cancel()
		return err
	}
	go c.ramp(workerCtx, command)
	return nil
}

func (c *Controller) RetiredCount(fanID string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.retired[fanID]
}

func (c *Controller) Stop(fanID string, incidentID string, generation uint64) bool {
	c.mu.Lock()
	if stop := c.workers[fanID]; stop != nil {
		stop()
		delete(c.workers, fanID)
	}
	c.mu.Unlock()
	return c.registry.Release(fanID, incidentID, generation)
}

func (c *Controller) ramp(ctx context.Context, command model.FanCommand) {
	select {
	case <-ctx.Done():
		return
	case <-context.Background().Done():
	}
}
