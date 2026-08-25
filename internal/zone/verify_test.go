package zone

import "testing"

func TestZoneRemapInvalidatesPriorSmokeWindow(t *testing.T) {
	state := NewState()
	state.AttachSensor("zone-3", "sensor-1")
	state.RecordSmoke("zone-4", 100, true)
	state.RecordSmoke("zone-4", 120, true)
	if !state.WindowActive("zone-4") {
		t.Fatal("fixture window not active")
	}
	state.Remap("sensor-1", "zone-3", "zone-4")
	if state.WindowActive("zone-4") || state.WindowSamples("zone-4") != 0 {
		t.Fatal("target zone inherited prior smoke window")
	}
	if !state.HasSensor("zone-4", "sensor-1") {
		t.Fatal("sensor not remapped")
	}
}
