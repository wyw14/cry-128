package power

import "github.com/wyw14/metrosmoke/internal/model"

type Permit struct {
	Epoch  uint64
	Ready  bool
	Source string
	Err    string
}

func NewPermit(state *State) Permit {
	value := state.Current()
	return Permit{Epoch: value.Epoch, Ready: value.Ready, Source: value.Source, Err: value.Error}
}

func (p Permit) Valid() bool { return p.Ready && p.Err == "" && p.Epoch > 0 }

func (p Permit) Proof(incident model.Incident) model.Proof {
	return model.Proof{IncidentID: incident.ID, Generation: incident.Generation, PowerReady: p.Valid(), Source: p.Source}
}
