package damper

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu       sync.Mutex
	closed   map[string]bool
	commands map[string]string
	sequence uint64
}

func NewState() *State { return &State{closed: map[string]bool{}, commands: map[string]string{}} }

func (s *State) Issue(damperID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequence++
	id := model.StableKey(damperID, string(rune(s.sequence)))
	s.commands[damperID] = id
	s.closed[damperID] = false
	return id
}

func (s *State) Feedback(damperID, commandID string, closed bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Only the command issued for the current round may settle feedback.
	// A late receipt from a previous (timed-out) round must not be reused,
	// otherwise a fresh retry reports isolated/closed on stale confirmation.
	if s.commands[damperID] == "" || s.commands[damperID] != commandID {
		return false
	}
	s.closed[damperID] = closed
	return closed
}

func (s *State) IsClosed(damperID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed[damperID]
}

func (s *State) CurrentCommand(damperID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commands[damperID]
}
