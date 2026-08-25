package service

import (
	"context"
	"github.com/wyw14/metrosmoke/internal/journal"
	"github.com/wyw14/metrosmoke/internal/model"
)

func (r *Runtime) StartIncident(zoneID string) (model.Incident, error) {
	incident, err := r.IncidentRegistry.Open(zoneID), error(nil)
	if incident.Valid() {
		r.State.PutIncident(incident)
		err = journal.CommitIncident(r.Store, incident)
	}
	return incident, err
}

func (r *Runtime) ApplyFan(ctx context.Context, incident model.Incident, fanID string, direction model.Direction) error {
	command := r.FansCommand(incident, fanID, direction)
	return r.FanController.Start(ctx, command)
}

func (r *Runtime) FansCommand(incident model.Incident, fanID string, direction model.Direction) model.FanCommand {
	power := r.Power.Current()
	return model.NewCommand(fanID, incident, direction, power.Epoch, incident.Generation)
}

func (r *Runtime) Recover() error { return r.Store.Replay() }
