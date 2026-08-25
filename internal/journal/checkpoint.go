package journal

import (
	"errors"
	"github.com/google/uuid"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Checkpoint struct {
	Revision      string `json:"revision"`
	IncidentCount int    `json:"incident_count"`
	RouteCount    int    `json:"route_count"`
	FanCount      int    `json:"fan_count"`
	PowerEpoch    uint64 `json:"power_epoch"`
}

func NewCheckpoint(snapshot model.Snapshot) Checkpoint {
	return Checkpoint{Revision: snapshot.Revision, IncidentCount: len(snapshot.Incidents), RouteCount: len(snapshot.Routes), FanCount: len(snapshot.Fans), PowerEpoch: snapshot.Power.Epoch}
}

func (c Checkpoint) Valid() bool { return c.Revision != "" && c.PowerEpoch > 0 }

func (c Checkpoint) Matches(snapshot model.Snapshot) bool {
	return c.Revision == snapshot.Revision && c.IncidentCount == len(snapshot.Incidents) && c.RouteCount == len(snapshot.Routes) && c.FanCount == len(snapshot.Fans) && c.PowerEpoch == snapshot.Power.Epoch
}

func (s *Store) Checkpoint() Checkpoint { return NewCheckpoint(s.Snapshot()) }

func (s *Store) Seal() (Checkpoint, error) {
	snapshot := s.Snapshot()
	if snapshot.Revision == "" {
		snapshot.Revision = uuid.NewString()
		if err := s.UpdateSnapshot(snapshot); err != nil {
			return Checkpoint{}, err
		}
	}
	checkpoint := NewCheckpoint(s.Snapshot())
	if !checkpoint.Valid() {
		return checkpoint, errors.New("invalid checkpoint")
	}
	return checkpoint, nil
}

func CompareCheckpoint(first, second Checkpoint) bool {
	return first.Revision == second.Revision && first.IncidentCount == second.IncidentCount && first.RouteCount == second.RouteCount && first.FanCount == second.FanCount && first.PowerEpoch == second.PowerEpoch
}
