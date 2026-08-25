package door

type Summary struct {
	Total  int `json:"total"`
	Ready  int `json:"ready"`
	Failed int `json:"failed"`
}

func (s *State) Summary() Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := Summary{Total: len(s.doors)}
	for id, ready := range s.doors {
		if ready && s.failures[id] == "" {
			result.Ready++
		}
		if s.failures[id] != "" {
			result.Failed++
		}
	}
	return result
}

func (s *State) Failure(id string) string { s.mu.RLock(); defer s.mu.RUnlock(); return s.failures[id] }

func (s *State) IDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []string{}
	for id := range s.doors {
		result = append(result, id)
	}
	return result
}

func (s *State) ReadyCount(ids []string) int {
	total := 0
	for _, id := range ids {
		if s.Ready(id) {
			total++
		}
	}
	return total
}
