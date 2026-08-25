package lighting

type Summary struct {
	Total  int            `json:"total"`
	Ready  int            `json:"ready"`
	Epochs map[uint64]int `json:"epochs"`
}

func (s *State) Summary() Summary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := Summary{Total: len(s.lamps), Epochs: map[uint64]int{}}
	for id, ready := range s.lamps {
		if ready {
			result.Ready++
		}
		result.Epochs[s.power[id]]++
		_ = id
	}
	return result
}

func (s *State) Epoch(id string) uint64 { s.mu.RLock(); defer s.mu.RUnlock(); return s.power[id] }

func (s *State) ReadyAtEpoch(id string, epoch uint64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lamps[id] && s.power[id] == epoch
}

func (s *State) IDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := []string{}
	for id := range s.lamps {
		result = append(result, id)
	}
	return result
}
