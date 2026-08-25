package service

import (
	"fmt"
	"github.com/wyw14/metrosmoke/internal/model"
	"time"
)

type AuditRecord struct {
	Component string    `json:"component"`
	Status    string    `json:"status"`
	Detail    string    `json:"detail"`
	At        time.Time `json:"at"`
}

func (r *Runtime) Audit() []AuditRecord {
	now := time.Now()
	fans := r.Fans.Summary()
	power := r.Power.Current()
	incidents := r.IncidentRegistry.Summary()
	journalMetrics := r.Store.Metrics()
	return []AuditRecord{
		{Component: "journal", Status: status(journalMetrics.Durable), Detail: r.Store.Describe(), At: now},
		{Component: "incidents", Status: status(incidents.Active >= 0), Detail: fmt.Sprintf("active=%d closed=%d", incidents.Active, incidents.Closed), At: now},
		{Component: "fans", Status: status(fans.Total > 0), Detail: fmt.Sprintf("total=%d running=%d owned=%d", fans.Total, fans.Running, fans.Owned), At: now},
		{Component: "power", Status: status(power.Ready), Detail: fmt.Sprintf("source=%s epoch=%d", power.Source, power.Epoch), At: now},
		{Component: "routes", Status: "ready", Detail: fmt.Sprintf("count=%d", len(r.Evacuation.Routes())), At: now},
	}
}

func status(value bool) string {
	if value {
		return "ready"
	}
	return "blocked"
}

func (r *Runtime) Operational() bool {
	for _, record := range r.Audit() {
		if record.Status == "blocked" {
			return false
		}
	}
	return true
}

func (r *Runtime) SnapshotHealth() []model.ComponentHealth {
	result := []model.ComponentHealth{}
	for _, record := range r.Audit() {
		result = append(result, model.Health(record.Component, record.Status == "ready", record.Detail))
	}
	return result
}

func (r *Runtime) AuditByComponent(component string) (AuditRecord, bool) {
	for _, record := range r.Audit() {
		if record.Component == component {
			return record, true
		}
	}
	return AuditRecord{}, false
}

func (r *Runtime) AuditMap() map[string]AuditRecord {
	result := map[string]AuditRecord{}
	for _, record := range r.Audit() {
		result[record.Component] = record
	}
	return result
}
