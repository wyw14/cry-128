package incident

import "time"

var modelTime = time.Now

func SetClock(fn func() time.Time) func() {
	old := modelTime
	modelTime = fn
	return func() { modelTime = old }
}
