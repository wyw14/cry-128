package model

import "time"

var timeNow = time.Now

func SetClockForTests(fn func() time.Time) func() {
	previous := timeNow
	timeNow = fn
	return func() { timeNow = previous }
}
