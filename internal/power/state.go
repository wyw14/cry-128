package power

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type State struct {
	mu      sync.RWMutex
	current model.PowerState
	history []model.PowerState
}

func NewState() *State {
	return &State{current: model.PowerState{Source: "traction", Epoch: 1, Ready: true}}
}

func (s *State) Current() model.PowerState { s.mu.RLock(); defer s.mu.RUnlock(); return s.current }

func (s *State) Transfer(source string, ready bool, errText string) model.PowerState {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current.Epoch++
	s.current.Source = source
	s.current.Ready = ready
	s.current.Error = errText
	s.history = append(s.history, s.current)
	return s.current
}

func (s *State) History() []model.PowerState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]model.PowerState(nil), s.history...)
}
