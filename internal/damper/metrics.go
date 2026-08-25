package damper

type Summary struct {
	Total   int `json:"total"`
	Closed  int `json:"closed"`
	Pending int `json:"pending"`
}

func (s *State) Summary() Summary {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := Summary{Total: len(s.commands)}
	for id, command := range s.commands {
		if s.closed[id] {
			result.Closed++
		} else if command != "" {
			result.Pending++
		}
	}
	return result
}

func (s *State) IsPending(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commands[id] != "" && !s.closed[id]
}

func (s *State) CommandCount() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.commands) }

func (s *State) ClosedIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := []string{}
	for id, closed := range s.closed {
		if closed {
			result = append(result, id)
		}
	}
	return result
}
