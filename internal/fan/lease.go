package fan

import (
	"errors"
	"github.com/google/uuid"
	"github.com/wyw14/metrosmoke/internal/model"
	"sync"
)

type Lease struct {
	ID         string          `json:"id"`
	FanID      string          `json:"fan_id"`
	IncidentID string          `json:"incident_id"`
	Generation uint64          `json:"generation"`
	Direction  model.Direction `json:"direction"`
	Fence      uint64          `json:"fence"`
	Active     bool            `json:"active"`
}

type LeaseBook struct {
	mu     sync.Mutex
	leases map[string]Lease
	fences map[string]uint64
}

func NewLeaseBook() *LeaseBook {
	return &LeaseBook{leases: map[string]Lease{}, fences: map[string]uint64{}}
}

func (b *LeaseBook) Acquire(fanID string, incident model.Incident, direction model.Direction) (Lease, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if current, ok := b.leases[fanID]; ok && current.Active && current.IncidentID != incident.ID {
		return Lease{}, errors.New("fan lease held")
	}
	b.fences[fanID]++
	lease := Lease{ID: uuid.NewString(), FanID: fanID, IncidentID: incident.ID, Generation: incident.Generation, Direction: direction, Fence: b.fences[fanID], Active: true}
	b.leases[fanID] = lease
	return lease, nil
}

func (b *LeaseBook) Release(lease Lease) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	current, ok := b.leases[lease.FanID]
	if !ok || current.ID != lease.ID || current.Fence != lease.Fence {
		return false
	}
	current.Active = false
	b.leases[lease.FanID] = current
	return true
}

func (b *LeaseBook) Current(fanID string) (Lease, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	value, ok := b.leases[fanID]
	return value, ok && value.Active
}

func (b *LeaseBook) Owns(lease Lease, incident model.Incident) bool {
	current, ok := b.Current(lease.FanID)
	return ok && current.ID == lease.ID && current.IncidentID == incident.ID && current.Generation == incident.Generation && current.Fence == lease.Fence
}

func (b *LeaseBook) List() []Lease {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := []Lease{}
	for _, value := range b.leases {
		result = append(result, value)
	}
	return result
}
