package incident

import (
	"github.com/wyw14/metrosmoke/internal/model"
	"testing"
)

func TestFireConfirmationNeedsIndependentSensorSources(t *testing.T) {
	incident := model.NewIncident("platform", 1)
	values := []Evidence{NewEvidence("optical-1", "", "raw-opacity", incident), NewEvidence("visibility-1", "optical-1", "visibility", incident)}
	if ConfirmedBy(values, incident, 2) {
		t.Fatal("derived visibility counted as an independent source")
	}
	values = append(values, NewEvidence("thermal-2", "", "temperature", incident))
	if !ConfirmedBy(values, incident, 2) {
		t.Fatal("independent thermal source was not counted")
	}
}
