// Package routine
// @Author:BanMing 
// @Date  :6/1/2021 12:19 AM

package routine

import (
	"bmserver/core/util"
	"bmserver/tags"
	"fmt"
	log "github.com/sirupsen/logrus"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	stopGoChan  = make(chan struct{})
	waitAll     util.WaitGroup
	waitRedis   sync.WaitGroup
	gorontineId uint64
)

func StopAll() {
	log.Infof("Stop all gorontine start...")
	close(stopGoChan)
	timeout := waitAll.WaitTimeout(60)
	if timeout {
		log.Infof("Stop all gorintine timeout,will be shutdown immmdiately")
	} else {
		log.Infof("Stop all gorontine gracefully")
	}
}

func run(fn func()) {
	if tags.DEBUG {
		_, file, line, _ := runtime.Caller(2)
		i := strings.LastIndex(file, "/") + 1
		i = strings.LastIndex(file[:i-1], "/") + 1
		createdAt := fmt.Sprintf("%s:%d", file[i:], line)

		currentId := atomic.AddUint64(&gorontineId, 1)
		currentCount := atomic.AddInt64(&Stats.RoutineCount, 1)
		log.Debugf("Starting Goroutine(id%d,count:%d,line:%s)", currentId, currentCount, createdAt)

		waitAll.Add(1)
		go func() {
			Try(fn, nil)
			remainCount := atomic.AddInt64(&Stats.RoutineCount, -1)
			log.Debugf("Goroutine terminated(id:%d, count:%d, line:%s)", currentId, remainCount, createdAt)

			waitAll.Done()
		}()
	} else {
		atomic.AddUint64(&gorontineId, 1)
		atomic.AddInt64(&Stats.RoutineCount, 1)

		waitAll.Add(1)
		go func() {
			Try(fn, nil)
			atomic.AddInt64(&Stats.RoutineCount, -1)
			waitAll.Done()
		}()
	}
}

func Go(fn func())  {

}
