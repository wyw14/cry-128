package door

type Coordinator struct {
	state     *State
	interlock *Interlock
}

func NewCoordinator(state *State, interlock *Interlock) *Coordinator {
	return &Coordinator{state: state, interlock: interlock}
}

func (c *Coordinator) Secure(ids []string) { c.interlock.Apply(ids) }

func (c *Coordinator) Block(id, reason string) { c.state.Fail(id, reason) }
