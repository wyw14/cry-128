package model

import (
	"errors"
	"strings"
)

var ErrInvalidIncident = errors.New("invalid incident")
var ErrStaleGeneration = errors.New("stale incident generation")
var ErrIncompleteProof = errors.New("incomplete safety proof")

func (i Incident) Valid() bool {
	return i.ID != "" && i.Generation > 0 && i.ZoneID != "" && i.State != ""
}

func (p Proof) Complete() bool {
	return p.DoorReady && p.LightReady && p.PowerReady && p.SmokeClear && p.Durable
}

func (p Proof) Matches(i Incident) bool {
	return p.IncidentID == i.ID && p.Generation == i.Generation
}

func NormalizeZone(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func NextState(current, next EventState) bool {
	allowed := map[EventState]map[EventState]bool{
		Detected:    {Confirmed: true, Closed: true},
		Confirmed:   {Controlling: true, Closed: true},
		Controlling: {Evacuating: true, Clearing: true},
		Evacuating:  {Clearing: true},
		Clearing:    {Closed: true, Controlling: true},
		Closed:      {},
	}
	return allowed[current][next]
}

func MergeError(current error, next error) error {
	if current != nil {
		return current
	}
	return next
}
