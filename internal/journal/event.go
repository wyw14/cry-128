package journal

import (
	"encoding/json"
	"github.com/google/uuid"
	"github.com/wyw14/metrosmoke/internal/model"
	"os"
	"sync"
)

type Entry struct {
	ID       string            `json:"id"`
	Kind     string            `json:"kind"`
	Incident *model.Incident   `json:"incident,omitempty"`
	Route    *model.Route      `json:"route,omitempty"`
	Fan      *model.Fan        `json:"fan,omitempty"`
	Power    *model.PowerState `json:"power,omitempty"`
}

type Store struct {
	mu       sync.Mutex
	path     string
	entries  []Entry
	snapshot model.Snapshot
}

func NewStore(path string) *Store {
	return &Store{path: path, snapshot: model.Snapshot{Revision: uuid.NewString()}}
}

func (s *Store) Append(entry Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry.ID = uuid.NewString()
	s.entries = append(s.entries, entry)
	return s.persistLocked()
}

func (s *Store) UpdateSnapshot(snapshot model.Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot.Revision = uuid.NewString()
	s.snapshot = snapshot
	return s.persistLocked()
}

func (s *Store) Snapshot() model.Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshot
}

func (s *Store) Entries() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]Entry, len(s.entries))
	copy(result, s.entries)
	return result
}

func (s *Store) persistLocked() error {
	if s.path == "" {
		return nil
	}
	payload := struct {
		Entries  []Entry        `json:"entries"`
		Snapshot model.Snapshot `json:"snapshot"`
	}{s.entries, s.snapshot}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err = os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
