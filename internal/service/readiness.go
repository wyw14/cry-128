package service

import (
	"fmt"
	"github.com/wyw14/metrosmoke/internal/model"
)

type Readiness struct {
	Ready           bool             `json:"ready"`
	Checks          []ReadinessCheck `json:"checks"`
	ActiveIncidents int              `json:"active_incidents"`
	PublishedRoutes int              `json:"published_routes"`
	RunningFans     int              `json:"running_fans"`
	Revision        string           `json:"revision"`
}

type ReadinessCheck struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

func (r *Runtime) Readiness() Readiness {
	snapshot := r.State.Snapshot()
	checks := []ReadinessCheck{r.checkJournal(), r.checkFans(), r.checkPower(), r.checkIncidents(snapshot), r.checkRoutes(snapshot)}
	ready := true
	for _, check := range checks {
		if !check.Passed {
			ready = false
		}
	}
	return Readiness{Ready: ready, Checks: checks, ActiveIncidents: model.ActiveIncidents(snapshot.Incidents), PublishedRoutes: model.PublishedRoutes(snapshot.Routes), RunningFans: model.RunningFans(snapshot.Fans), Revision: snapshot.Revision}
}

func (r *Runtime) checkJournal() ReadinessCheck {
	metrics := r.Store.Metrics()
	return ReadinessCheck{Name: "journal", Passed: metrics.Durable, Message: fmt.Sprintf("entries=%d revision=%s", metrics.Entries, metrics.Revision)}
}

func (r *Runtime) checkFans() ReadinessCheck {
	summary := r.Fans.Summary()
	return ReadinessCheck{Name: "fans", Passed: summary.Total > 0, Message: fmt.Sprintf("total=%d running=%d", summary.Total, summary.Running)}
}

func (r *Runtime) checkPower() ReadinessCheck {
	power := r.Power.Current()
	passed := power.Ready && power.Error == ""
	return ReadinessCheck{Name: "power", Passed: passed, Message: fmt.Sprintf("source=%s epoch=%d", power.Source, power.Epoch)}
}

func (r *Runtime) checkIncidents(snapshot model.Snapshot) ReadinessCheck {
	active := model.ActiveIncidents(snapshot.Incidents)
	return ReadinessCheck{Name: "incidents", Passed: true, Message: fmt.Sprintf("active=%d total=%d", active, len(snapshot.Incidents))}
}

func (r *Runtime) checkRoutes(snapshot model.Snapshot) ReadinessCheck {
	published := model.PublishedRoutes(snapshot.Routes)
	complete := true
	for _, route := range snapshot.Routes {
		if route.Published && !route.Proof.Complete() {
			complete = false
		}
	}
	return ReadinessCheck{Name: "routes", Passed: complete, Message: fmt.Sprintf("published=%d total=%d", published, len(snapshot.Routes))}
}

func (r *Runtime) FailedChecks() []ReadinessCheck {
	result := []ReadinessCheck{}
	for _, check := range r.Readiness().Checks {
		if !check.Passed {
			result = append(result, check)
		}
	}
	return result
}

func (r *Runtime) CheckNamed(name string) (ReadinessCheck, bool) {
	for _, check := range r.Readiness().Checks {
		if check.Name == name {
			return check, true
		}
	}
	return ReadinessCheck{}, false
}

func (value Readiness) Message() string {
	if value.Ready {
		return "metrosmoke ready"
	}
	return fmt.Sprintf("metrosmoke blocked by %d checks", len(value.Checks))
}

func (value Readiness) CheckCount() int { return len(value.Checks) }

func (value Readiness) PassedCount() int {
	total := 0
	for _, check := range value.Checks {
		if check.Passed {
			total++
		}
	}
	return total
}

func (value Readiness) FailedCount() int { return value.CheckCount() - value.PassedCount() }
