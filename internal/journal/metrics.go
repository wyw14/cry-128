package journal

import (
	"fmt"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Metrics struct {
	Entries   int    `json:"entries"`
	Incidents int    `json:"incidents"`
	Routes    int    `json:"routes"`
	Fans      int    `json:"fans"`
	Durable   bool   `json:"durable"`
	Revision  string `json:"revision"`
}

func (s *Store) Metrics() Metrics {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := Metrics{Entries: len(s.entries), Revision: s.snapshot.Revision, Durable: true}
	for _, entry := range s.entries {
		switch entry.Kind {
		case "incident":
			result.Incidents++
		case "route":
			result.Routes++
		case "fan":
			result.Fans++
		}
	}
	return result
}

func (s *Store) EventKinds() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := map[string]int{}
	for _, entry := range s.entries {
		result[entry.Kind]++
	}
	return result
}

func (s *Store) Last(kind string) (Entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.entries) - 1; i >= 0; i-- {
		if s.entries[i].Kind == kind {
			return s.entries[i], true
		}
	}
	return Entry{}, false
}

func (s *Store) DurableRevision() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshot.Revision
}

func (s *Store) Describe() string {
	metrics := s.Metrics()
	return fmt.Sprintf("entries=%d revision=%s", metrics.Entries, metrics.Revision)
}

func SnapshotReady(snapshot model.Snapshot) bool { return snapshot.Revision != "" }

func MergeSnapshots(first, second model.Snapshot) model.Snapshot {
	result := first
	result.Incidents = append(result.Incidents, second.Incidents...)
	result.Routes = append(result.Routes, second.Routes...)
	result.Fans = append(result.Fans, second.Fans...)
	if second.Revision != "" {
		result.Revision = second.Revision
	}
	return result
}
