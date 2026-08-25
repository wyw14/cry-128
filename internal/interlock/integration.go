package interlock

import "github.com/wyw14/metrosmoke/internal/model"

func Merge(base model.InterlockResult, next model.InterlockResult) model.InterlockResult {
	base.DoorReady = base.DoorReady && next.DoorReady
	base.FanReady = base.FanReady && next.FanReady
	base.LightReady = base.LightReady && next.LightReady
	base.PowerReady = base.PowerReady && next.PowerReady
	if base.Err == "" {
		base.Err = next.Err
	}
	return base
}

func Controlled(result model.InterlockResult) bool {
	return result.DoorReady && result.FanReady && result.LightReady && result.PowerReady && result.Err == ""
}
