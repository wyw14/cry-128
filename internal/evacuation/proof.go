package evacuation

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/model"
)

type ProofSet struct {
	IncidentID string      `json:"incident_id"`
	Generation uint64      `json:"generation"`
	Door       model.Proof `json:"door"`
	Light      model.Proof `json:"light"`
	Power      model.Proof `json:"power"`
	Smoke      model.Proof `json:"smoke"`
	Durable    bool        `json:"durable"`
}

func NewProofSet(incident model.Incident) ProofSet {
	return ProofSet{IncidentID: incident.ID, Generation: incident.Generation}
}

func (p *ProofSet) AddDoor(value model.Proof) error {
	if err := p.validate(value); err != nil {
		return err
	}
	p.Door = value
	return nil
}

func (p *ProofSet) AddLight(value model.Proof) error {
	if err := p.validate(value); err != nil {
		return err
	}
	p.Light = value
	return nil
}

func (p *ProofSet) AddPower(value model.Proof) error {
	if err := p.validate(value); err != nil {
		return err
	}
	p.Power = value
	return nil
}

func (p *ProofSet) AddSmoke(value model.Proof) error {
	if err := p.validate(value); err != nil {
		return err
	}
	p.Smoke = value
	return nil
}

func (p ProofSet) validate(value model.Proof) error {
	if value.IncidentID != p.IncidentID || value.Generation != p.Generation {
		return errors.New("proof generation mismatch")
	}
	return nil
}

func (p *ProofSet) Seal() model.Proof {
	value := model.Proof{IncidentID: p.IncidentID, Generation: p.Generation, DoorReady: p.Door.DoorReady, LightReady: p.Light.LightReady, PowerReady: p.Power.PowerReady, SmokeClear: p.Smoke.SmokeClear, Durable: p.Durable, Source: "proof-set"}
	return value
}

func (p *ProofSet) MarkDurable() { p.Durable = true }

func (p ProofSet) Complete() bool { return p.Seal().Complete() }
