package fan

import "github.com/wyw14/metrosmoke/internal/model"

func Restore(registry *Registry, snapshot model.Snapshot) {
	for _, value := range snapshot.Fans {
		registry.mu.Lock()
		registry.fans[value.ID] = value
		if value.Owner != "" {
			registry.owners[value.ID] = value.Owner
		}
		registry.mu.Unlock()
	}
}

func DirectionReady(fan model.Fan, direction model.Direction, powerEpoch uint64) bool {
	return fan.Direction == direction && fan.PowerEpoch == powerEpoch && fan.Running
}
