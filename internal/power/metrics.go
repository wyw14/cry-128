package power

type Summary struct {
	Source    string `json:"source"`
	Epoch     uint64 `json:"epoch"`
	Ready     bool   `json:"ready"`
	Failures  int    `json:"failures"`
	Transfers int    `json:"transfers"`
}

func (s *State) Summary() Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := Summary{Source: s.current.Source, Epoch: s.current.Epoch, Ready: s.current.Ready, Transfers: len(s.history)}
	for _, value := range s.history {
		if value.Error != "" || !value.Ready {
			result.Failures++
		}
	}
	return result
}

func (s *State) IsCurrent(epoch uint64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current.Epoch == epoch
}

func (s *State) ReadyAt(epoch uint64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current.Epoch == epoch && s.current.Ready && s.current.Error == ""
}

func (s *State) LastFailure() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := len(s.history) - 1; i >= 0; i-- {
		if s.history[i].Error != "" {
			return s.history[i].Error
		}
	}
	return ""
}
