// Package routine
// @Author:BanMing
// @Date  :6/3/2021 4:17 PM

package routine

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"runtime/debug"
	"sync/atomic"
	"time"
)

// Try-catch wrapper
func Try(fn func(), catch func(interface{})) {
	defer func() {
		if err := recover(); err != nil {
			if catch == nil {
				logrus.Error("Try panic: %s", err)
				fmt.Fprintln(logrus.StandardLogger().Out, string(debug.Stack()))
			} else {
				catch(err)
			}
			atomic.AddInt64(&Stats.PanicCount, 1)
			Stats.LatestPanicTime = time.Now()
		}
	}()
	fn()
}
