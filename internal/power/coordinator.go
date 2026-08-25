package power

import "github.com/wyw14/metrosmoke/internal/model"

type Coordinator struct{ state *State }

func NewCoordinator(state *State) *Coordinator { return &Coordinator{state: state} }

func (c *Coordinator) Switch(source string, ready bool, errText string) model.PowerState {
	return c.state.Transfer(source, ready, errText)
}

func (c *Coordinator) Permit() Permit { return NewPermit(c.state) }

func (c *Coordinator) Current() model.PowerState { return c.state.Current() }
