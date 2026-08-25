package sensor

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"testing"
	"time"
)

func TestSmokeClearanceWindowBreaksOnTelemetryGap(t *testing.T) {
	incident := model.NewIncident("tunnel-a", 1)
	window := NewWindow("tunnel-a", incident)
	start := time.Unix(100, 0)
	sample := func(at time.Time) model.SensorSample {
		return model.SensorSample{SensorID: "optical-1", ZoneID: incident.ZoneID, IncidentID: incident.ID, Generation: incident.Generation, Visibility: 0.9, Online: true, At: at}
	}
	window.Add(sample(start))
	window.Add(sample(start.Add(20 * time.Second)))
	if window.Add(sample(start.Add(4 * time.Minute))) {
		t.Fatal("telemetry gap counted as continuous dwell")
	}
	if window.Duration() != 0 {
		t.Fatalf("window retained duration %s", window.Duration())
	}
	window.Add(sample(start.Add(4*time.Minute + 20*time.Second)))
	if !window.Add(sample(start.Add(4*time.Minute + 40*time.Second))) {
		t.Fatal("new continuous window did not clear")
	}
}
