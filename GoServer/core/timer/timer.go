// Package timer
// @Author:BanMing 
// @Date  :6/7/2021 11:38 PM

package timer

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"math"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

const (
	loopForever = -1
)

const (
	SECOND = 60
	HOUR   = 60 * SECOND
	DAY    = 24 * HOUR
)

var (
	logger = logrus.WithField("component", "timer")

	// manager manages all timers
	manager = &struct {
		incrementId int64            // auto increment id
		timers      map[int64]*Timer // all timers

		muClosingTimer sync.Mutex
		closingTimer   []int64
		muCreatedTimer sync.Mutex
		createdTimer   []*Timer
	}{}

	// precision indicates the precision of timer, default is time.Second
	precision = time.Second
)

type (
	// TimeFunc represents a function which will be called periodically in main
	// logic goroutine
	TimerFunc func()

	TimerCondition interface {
		Check(time2 time.Time) bool
	}

	// Timer represents a Cron job
	Timer struct {
		id        int64         // timer id
		fn        TimerFunc     // function that execute
		createAt  int64         // timer create time
		interval  time.Duration // execution interval
		condition TimerCondition
		elapse    int64 // total elapse time
		closed    int32 // is timer closed
		counter   int   // counter
	}
)

func init() {
	manager.timers = map[int64]*Timer{}
}

// Id returns id of current timer
func (t *Timer) Id() int64 {
	return t.id
}

// Stop turns off a timer. After Stop,fn will not be called forever
func (t *Timer) Stop() {
	if atomic.AddInt32(&t.closed, 1) != 1 {
		return
	}

	t.counter = 0
}


// execute job function with protection
func safecall(id int64, fn TimerFunc) {
	defer func() {
		if err := recover(); err != nil {
			logger.Errorf("Call timer function error, TimerID=%d, Error=%v", id, err)
			fmt.Fprintln(logger.Logger.Out, string(debug.Stack()))
		}
	}()

	fn()
}

func Cron() {
	if len(manager.createdTimer) > 0 {
		manager.muCreatedTimer.Lock()
		for _, t := range manager.createdTimer {
			manager.timers[t.id] = t
		}
		manager.createdTimer = manager.createdTimer[:0]
		manager.muCreatedTimer.Unlock()
	}

	if len(manager.timers) < 1 {
		return
	}

	now := time.Now()
	unn := now.UnixNano()
	for id, t := range manager.timers {
		if t.counter == loopForever || t.counter > 0 {
			// condition timer
			if t.condition != nil {
				if t.condition.Check(now) {
					safecall(t.id, t.fn)
				}
				continue
			}

			// execute job
			if t.createAt+t.elapse <= unn {
				safecall(id, t.fn)
				t.elapse += int64(t.interval)

				// update timer counter
				if t.counter != loopForever && t.counter > 0 {
					t.counter--
				}
			}
		}

		// prevent chClosingTimer exceed
		if t.counter == 0 {
			manager.muClosingTimer.Lock()
			manager.closingTimer = append(manager.closingTimer, t.id)
			manager.muClosingTimer.Unlock()
			continue
		}
	}

	if len(manager.closingTimer) > 0 {
		manager.muClosingTimer.Lock()
		for _, id := range manager.closingTimer {
			delete(manager.timers, id)
		}
		manager.closingTimer = manager.closingTimer[:0]
		manager.muClosingTimer.Unlock()
	}
}

// NewTimer returns a new Timer containing a function that will be called
// with a period specified by the duration argument. It adjusts the intervals
// for slow receivers.
// The duration d must be greater than zero; if not, NewTimer will panic.
// Stop the timer to release associated resources.
func NewTimer(interval time.Duration, fn TimerFunc) *Timer {
	return NewCountTimer(interval, loopForever, fn)
}

// NewCountTimer returns a new Timer containing a function that will be called
// with a period specified by the duration argument. After count times, timer
// will be stopped automatically, It adjusts the intervals for slow receivers.
// The duration d must be greater than zero; if not, NewTimer will panic.
// Stop the timer to release associated resources.
func NewCountTimer(interval time.Duration, count int, fn TimerFunc) *Timer {
	if fn == nil {
		panic("timer: nil timer function")
	}
	if interval <= 0 {
		panic("non-positive interval for NewTimer")
	}

	id := atomic.AddInt64(&manager.incrementId, 1)
	t := &Timer{
		id:       id,
		fn:       fn,
		createAt: time.Now().UnixNano(),
		interval: interval,
		elapse:   int64(interval), // first execution will be after interval
		counter:  count,
	}

	manager.muCreatedTimer.Lock()
	manager.createdTimer = append(manager.createdTimer, t)
	manager.muCreatedTimer.Unlock()
	return t
}

func NewAfterTimer(interval time.Duration, fn TimerFunc) *Timer {
	return NewCountTimer(interval, 1, fn)
}

// type TestCondition byte
//
// // Every year
// func(t TestCondition) Check(now time.Time)bool {
// 	return now.Year() == 0
// }
//
// NewCondTimer(TestCondition{}, func(){})
func NewCondTimer(condition TimerCondition, fn TimerFunc) *Timer {
	if condition == nil {
		panic("timer: nil condition")
	}

	t := NewCountTimer(time.Duration(math.MaxInt64), loopForever, fn)
	t.condition = condition

	return t
}

// SetPrecision set the ticker precision, and time precision can not less
// than a Millisecond, and can not change after application running. The default
// precision is time.Second
func SetPrecision(p time.Duration) {
	if p < time.Millisecond {
		panic("time p can not less than a Millisecond")
	}
	precision = p
}

func Precision() time.Duration {
	return precision
}