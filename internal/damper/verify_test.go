package damper

import (
	"testing"
	"time"
)

func TestDamperRetryRequiresCurrentCommandFeedback(t *testing.T) {
	log := NewCommandLog()
	start := time.Unix(100, 0)
	first := log.Issue("damper-2", start)
	second := log.Issue("damper-2", start.Add(time.Second))
	if _, err := log.Complete("damper-2", first.ID, start.Add(2*time.Second)); err == nil {
		t.Fatal("stale feedback accepted")
	}
	if !log.Pending("damper-2") {
		t.Fatal("retry no longer pending")
	}
	if _, err := log.Complete("damper-2", second.ID, start.Add(3*time.Second)); err != nil {
		t.Fatal(err)
	}
	if log.Pending("damper-2") {
		t.Fatal("current retry not completed")
	}
}
