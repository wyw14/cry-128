package lighting

import "github.com/wyw14/metrosmoke/internal/model"

type Controller struct{ state *State }

func NewController(state *State) *Controller { return &Controller{state: state} }

func (c *Controller) Illuminate(ids []string, epoch uint64) {
	for _, id := range ids {
		c.state.Set(id, true, epoch)
	}
}

func (c *Controller) Dim(ids []string) {
	for _, id := range ids {
		c.state.Set(id, false, 0)
	}
}

func (c *Controller) Proof(incident model.Incident, ids []string) model.Proof {
	return c.state.Proof(incident, ids)
}

func (c *Controller) Ready(ids []string) bool { return c.state.AllReady(ids) }
