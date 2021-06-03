// Package routine
// @Author:BanMing
// @Date  :6/3/2021 4:11 PM

package routine

import "time"

var Stats struct {
	PanicCount      int64
	LatestPanicTime time.Time
	RoutineCount    int64
}

