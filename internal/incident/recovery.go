package incident

import (
	"github.com/wyw14/metrosmoke/internal/journal"
	"github.com/wyw14/metrosmoke/internal/model"
)

func Recover(store *journal.Store, registry *Registry) []model.Incident {
	result := []model.Incident{}
	for _, entry := range store.Entries() {
		if entry.Incident == nil {
			continue
		}
		value := *entry.Incident
		if current, ok := registry.Get(value.ZoneID); !ok || current.Generation <= value.Generation {
			registry.current[value.ZoneID] = value
			registry.generations[value.ZoneID] = value.Generation
			result = append(result, value)
		}
	}
	return result
}
