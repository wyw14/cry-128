package power

import "github.com/wyw14/metrosmoke/internal/model"

func DirectionProof(fan model.Fan, power model.PowerState, direction model.Direction) bool {
	return fan.Direction == direction && fan.PowerEpoch == power.Epoch && power.Ready
}

func RouteReady(power model.PowerState, lighting model.Proof) bool {
	return lighting.LightReady
}

func PreserveFailure(power model.PowerState, result model.InterlockResult) model.InterlockResult {
	return result
}
