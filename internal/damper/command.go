package damper

import (
	"errors"
	"github.com/google/uuid"
	"time"
)

type Command struct {
	ID          string    `json:"id"`
	DamperID    string    `json:"damper_id"`
	Attempt     uint64    `json:"attempt"`
	IssuedAt    time.Time `json:"issued_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	Closed      bool      `json:"closed"`
}

type CommandLog struct {
	commands map[string]Command
	attempts map[string]uint64
}

func NewCommandLog() *CommandLog {
	return &CommandLog{commands: map[string]Command{}, attempts: map[string]uint64{}}
}

func (l *CommandLog) Issue(damperID string, at time.Time) Command {
	l.attempts[damperID]++
	command := Command{ID: uuid.NewString(), DamperID: damperID, Attempt: l.attempts[damperID], IssuedAt: at}
	l.commands[damperID] = command
	return command
}

func (l *CommandLog) Complete(damperID, commandID string, at time.Time) (Command, error) {
	current, ok := l.commands[damperID]
	if !ok || current.ID != commandID {
		// Reject receipts that belong to a previous (timed-out) round so a
		// retry only consumes confirmation for the command it actually issued.
		return Command{}, errors.New("stale damper feedback")
	}
	current.Closed = true
	current.CompletedAt = at
	l.commands[damperID] = current
	return current, nil
}

func (l *CommandLog) Current(damperID string) (Command, bool) {
	value, ok := l.commands[damperID]
	return value, ok
}

func (l *CommandLog) Pending(damperID string) bool {
	value, ok := l.Current(damperID)
	return ok && !value.Closed
}

func (l *CommandLog) Attempt(damperID string) uint64 { return l.attempts[damperID] }

func (l *CommandLog) Reset(damperID string) {
	delete(l.commands, damperID)
	delete(l.attempts, damperID)
}
