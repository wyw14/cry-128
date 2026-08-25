package journal

import (
	"errors"
	"github.com/wyw14/metrosmoke/internal/model"
)

var ErrCommit = errors.New("journal commit failed")

type Committer interface {
	Append(Entry) error
	UpdateSnapshot(model.Snapshot) error
}

func CommitRoute(store Committer, route model.Route, snapshot model.Snapshot) error {
	if err := store.Append(Entry{Kind: "route", Route: &route}); err != nil {
		return err
	}
	return store.UpdateSnapshot(snapshot)
}

func CommitIncident(store Committer, incident model.Incident) error {
	return store.Append(Entry{Kind: "incident", Incident: &incident})
}

func CommitFan(store Committer, fan model.Fan) error {
	return store.Append(Entry{Kind: "fan", Fan: &fan})
}
