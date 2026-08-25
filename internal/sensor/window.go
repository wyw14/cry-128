package sensor

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"time"
)

type Window struct {
	ZoneID          string               `json:"zone_id"`
	IncidentID      string               `json:"incident_id"`
	Generation      uint64               `json:"generation"`
	Samples         []model.SensorSample `json:"samples"`
	MaxGap          time.Duration        `json:"max_gap"`
	MinimumDuration time.Duration        `json:"minimum_duration"`
	Threshold       float64              `json:"threshold"`
}

func NewWindow(zoneID string, incident model.Incident) Window {
	return Window{ZoneID: model.NormalizeZone(zoneID), IncidentID: incident.ID, Generation: incident.Generation, MaxGap: 60 * time.Second, MinimumDuration: 30 * time.Second, Threshold: 0.8}
}

func (w *Window) Add(sample model.SensorSample) bool {
	if sample.ZoneID != w.ZoneID || sample.IncidentID != w.IncidentID || sample.Generation != w.Generation || !sample.Online {
		w.Samples = nil
		return false
	}
	if len(w.Samples) > 0 && sample.At.Sub(w.Samples[len(w.Samples)-1].At) > w.MaxGap {
		// The gap since the last sample exceeds the continuity limit, meaning
		// sampling was interrupted (e.g. a detector wire break with no samples
		// mid-timeline). The evidence on either side of the outage is not
		// continuous, so discard the stale pre-outage samples and begin a fresh
		// accumulation from this reading. Without this, a single recovered
		// low-value reading would inherit the stale clear window and immediately
		// declare smoke clear. MaxGap is a configured threshold, not an observed
		// maximum, so it must not be mutated here.
		w.Samples = nil
	}
	w.Samples = append(w.Samples, sample)
	return w.Clear()
}

func (w Window) Clear() bool {
	if len(w.Samples) < 2 {
		return false
	}
	first := w.Samples[0]
	last := w.Samples[len(w.Samples)-1]
	if last.At.Sub(first.At) < w.MinimumDuration {
		return false
	}
	for _, sample := range w.Samples {
		if sample.Visibility < w.Threshold || !sample.Online {
			return false
		}
	}
	return true
}

func (w *Window) Reset() { w.Samples = nil }

func (w Window) Duration() time.Duration {
	if len(w.Samples) < 2 {
		return 0
	}
	return w.Samples[len(w.Samples)-1].At.Sub(w.Samples[0].At)
}

func (w Window) Latest() (model.SensorSample, bool) {
	if len(w.Samples) == 0 {
		return model.SensorSample{}, false
	}
	return w.Samples[len(w.Samples)-1], true
}

func (w Window) Proof() model.Proof {
	return model.Proof{IncidentID: w.IncidentID, Generation: w.Generation, SmokeClear: w.Clear(), Source: "sensor-window"}
}
