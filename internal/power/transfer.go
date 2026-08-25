package power

import (
	"errors"
	"github.com/google/uuid"
	"github.com/wyw14/metrosmoke/internal/model"
	"time"
)

type Transfer struct {
	ID            string    `json:"id"`
	From          string    `json:"from"`
	To            string    `json:"to"`
	PreviousEpoch uint64    `json:"previous_epoch"`
	Epoch         uint64    `json:"epoch"`
	StartedAt     time.Time `json:"started_at"`
	FinishedAt    time.Time `json:"finished_at,omitempty"`
	Ready         bool      `json:"ready"`
	Error         string    `json:"error,omitempty"`
}

func BeginTransfer(current model.PowerState, target string, at time.Time) Transfer {
	return Transfer{ID: uuid.NewString(), From: current.Source, To: target, PreviousEpoch: current.Epoch, Epoch: current.Epoch + 1, StartedAt: at}
}

func (t *Transfer) Complete(at time.Time) model.PowerState {
	t.FinishedAt = at
	t.Ready = true
	t.Error = ""
	return model.PowerState{Source: t.To, Epoch: t.Epoch, Ready: true}
}

func (t *Transfer) Fail(at time.Time, err error) model.PowerState {
	t.FinishedAt = at
	t.Ready = false
	if err != nil {
		t.Error = err.Error()
	} else {
		t.Error = "power transfer failed"
	}
	return model.PowerState{Source: t.To, Epoch: t.Epoch, Ready: false, Error: t.Error}
}

func (t Transfer) Valid() bool { return t.ID != "" && t.To != "" && t.Epoch == t.PreviousEpoch+1 }

func (t Transfer) CurrentProof(epoch uint64) bool {
	return t.Ready && t.Error == "" && t.Epoch == epoch
}

func ValidateTransfer(t Transfer) error {
	if !t.Valid() {
		return errors.New("invalid power transfer")
	}
	if t.FinishedAt.Before(t.StartedAt) {
		return errors.New("invalid transfer timestamps")
	}
	return nil
}
