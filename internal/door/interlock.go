package door

import "github.com/wyw14/metrosmoke/internal/model"

type Interlock struct{ state *State }

func NewInterlock(state *State) *Interlock { return &Interlock{state: state} }

func (i *Interlock) Check(incident model.Incident, ids []string) model.Proof {
	return i.state.Proof(incident, ids)
}

func (i *Interlock) Apply(ids []string) {
	for _, id := range ids {
		i.state.Set(id, true)
	}
}
