package model

import "time"

type EventState string

const (
	Detected    EventState = "detected"
	Confirmed   EventState = "confirmed"
	Controlling EventState = "controlling"
	Evacuating  EventState = "evacuating"
	Clearing    EventState = "clearing"
	Closed      EventState = "closed"
)

type Direction string

const (
	Supply  Direction = "supply"
	Exhaust Direction = "exhaust"
	Stopped Direction = "stopped"
)

type Incident struct {
	ID         string     `json:"id"`
	Generation uint64     `json:"generation"`
	ZoneID     string     `json:"zone_id"`
	State      EventState `json:"state"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type Proof struct {
	IncidentID string `json:"incident_id"`
	Generation uint64 `json:"generation"`
	DoorReady  bool   `json:"door_ready"`
	LightReady bool   `json:"light_ready"`
	PowerReady bool   `json:"power_ready"`
	SmokeClear bool   `json:"smoke_clear"`
	Durable    bool   `json:"durable"`
	Source     string `json:"source"`
}

type Route struct {
	ID         string    `json:"id"`
	IncidentID string    `json:"incident_id"`
	ZoneID     string    `json:"zone_id"`
	Published  bool      `json:"published"`
	Proof      Proof     `json:"proof"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Fan struct {
	ID           string    `json:"id"`
	Direction    Direction `json:"direction"`
	Speed        int       `json:"speed"`
	Owner        string    `json:"owner"`
	PowerEpoch   uint64    `json:"power_epoch"`
	CommandEpoch uint64    `json:"command_epoch"`
	Running      bool      `json:"running"`
}

type FanCommand struct {
	FanID        string
	IncidentID   string
	Generation   uint64
	Direction    Direction
	PowerEpoch   uint64
	CommandEpoch uint64
}

type DamperFeedback struct {
	CommandID string
	Closed    bool
	At        time.Time
}

type SensorSample struct {
	SensorID   string
	ZoneID     string
	IncidentID string
	Generation uint64
	Opacity    float64
	Visibility float64
	At         time.Time
	Online     bool
}

type PowerState struct {
	Source string `json:"source"`
	Epoch  uint64 `json:"epoch"`
	Ready  bool   `json:"ready"`
	Error  string `json:"error,omitempty"`
}

type InterlockResult struct {
	IncidentID string `json:"incident_id"`
	Generation uint64 `json:"generation"`
	DoorReady  bool   `json:"door_ready"`
	FanReady   bool   `json:"fan_ready"`
	LightReady bool   `json:"light_ready"`
	PowerReady bool   `json:"power_ready"`
	Err        string `json:"error,omitempty"`
}

type Snapshot struct {
	Incidents []Incident `json:"incidents"`
	Routes    []Route    `json:"routes"`
	Fans      []Fan      `json:"fans"`
	Power     PowerState `json:"power"`
	Revision  string     `json:"revision"`
}
