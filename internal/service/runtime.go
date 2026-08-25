package service

import (
	"encoding/json"
	"github.com/wyw14/metrosmoke/internal/damper"
	"github.com/wyw14/metrosmoke/internal/door"
	"github.com/wyw14/metrosmoke/internal/evacuation"
	"github.com/wyw14/metrosmoke/internal/fan"
	"github.com/wyw14/metrosmoke/internal/incident"
	"github.com/wyw14/metrosmoke/internal/interlock"
	"github.com/wyw14/metrosmoke/internal/journal"
	"github.com/wyw14/metrosmoke/internal/lighting"
	"github.com/wyw14/metrosmoke/internal/power"
	"github.com/wyw14/metrosmoke/internal/sensor"
	"github.com/wyw14/metrosmoke/internal/zone"
	"net/http"
)

type Runtime struct {
	Store            *journal.Store
	State            *journal.State
	IncidentRegistry *incident.Registry
	Fans             *fan.Registry
	FanController    *fan.Controller
	Dampers          *damper.Coordinator
	Doors            *door.Interlock
	Evacuation       *evacuation.Coordinator
	Lighting         *lighting.Controller
	Sensors          *sensor.Coordinator
	Power            *power.Coordinator
	InterlockManager *interlock.Manager
	ZoneState        *zone.State
}

func NewRuntime(path string) *Runtime {
	store := journal.NewStore(path)
	state := journal.NewState()
	incidents := incident.NewRegistry()
	fans := fan.NewRegistry()
	fans.Add("fan-north")
	fans.Add("fan-south")
	fanController := fan.NewController(fans)
	damperState := damper.NewState()
	dampers := damper.NewCoordinator(damperState)
	doorState := door.NewState()
	doors := door.NewInterlock(doorState)
	lightingState := lighting.NewState()
	lights := lighting.NewController(lightingState)
	planner := evacuation.NewPlanner(store)
	evacuationCoordinator := evacuation.NewCoordinator(planner, doors, lights)
	sensorState := sensor.NewState()
	receiver := sensor.NewReceiver(sensorState)
	sensors := sensor.NewCoordinator(sensorState, receiver)
	powerState := power.NewState()
	powers := power.NewCoordinator(powerState)
	locks := interlock.NewManager(fans, doors, dampers)
	return &Runtime{Store: store, State: state, IncidentRegistry: incidents, Fans: fans, FanController: fanController, Dampers: dampers, Doors: doors, Evacuation: evacuationCoordinator, Lighting: lights, Sensors: sensors, Power: powers, InterlockManager: locks, ZoneState: zone.NewState()}
}

func (r *Runtime) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (r *Runtime) Operations(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, r.OperationsView())
}

func (r *Runtime) Equipment(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, r.EquipmentView())
}

func (r *Runtime) Interlocks(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, r.InterlockView())
}

func (r *Runtime) Incidents(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, r.IncidentView())
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
