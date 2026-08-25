package journal

import (
	"encoding/json"
	"github.com/wyw14/metrosmoke/internal/model"
	"os"
)

func (s *Store) Replay() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.path == "" {
		return nil
	}
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var payload struct {
		Entries  []Entry        `json:"entries"`
		Snapshot model.Snapshot `json:"snapshot"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	s.entries = payload.Entries
	s.snapshot = payload.Snapshot
	return nil
}

func (s *Store) RestoreIncident(id string) (model.Incident, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var found model.Incident
	ok := false
	for _, entry := range s.entries {
		if entry.Incident != nil && entry.Incident.ID == id {
			found = *entry.Incident
			ok = true
		}
	}
	return found, ok
}
