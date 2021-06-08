// Package scheduler
// @Author:BanMing 
// @Date  :6/7/2021 11:25 PM

package scheduler

import (
	"bmserver/core/network/packet"
	"bmserver/core/routine"
	"bmserver/core/timer"
	log "github.com/sirupsen/logrus"
	"sync/atomic"
	"time"
)

// 1个8核服务器，开4台战斗服
const queueBackLog = 4096

//var scheduler=

type Scheduler struct {
	started, stop int32
	chDead        chan struct{}
	chFunc        chan func()
	chPackets     chan *packet.RecvMessage
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		chDead:    make(chan struct{}),
		chFunc:    make(chan func(), queueBackLog),
		chPackets: make(chan *packet.RecvMessage, queueBackLog),
	}
}

func Process(pack *packet.RecvMessage) {
	var (
		session = pack.Session
		handler = pack.Handler
		pbMsg   = pack.Payload
	)
	if err := handler.Handle(session, pbMsg); err != nil {
		log.Errorf("Handle %d error: %v", handler.MSGID(), err)
	}
}

func (sched *Scheduler) Start() {
	if atomic.AddInt32(&sched.started, 1) != 1 {
		return
	}

	ticker := time.NewTicker(timer.Precision())
	defer func() {
		close(sched.chDead)
		ticker.Stop()
	}()

loop:
	for {
		select {
		case fn, ok := <-sched.chFunc:
			if !ok {
				log.Warnf("Scheduler function queue was closed")
				sched.chFunc = nil
				if sched.chPackets == nil {
					break loop
				}
				continue
			}
			if fn == nil {
				log.Errorf("Scheduler receive a nil function")
				continue
			}
			routine.Try(fn, nil)
		case pack, ok := <-sched.chPackets:
			if !ok {
				log.Warnf("Scheduler packets queue was closed")
				sched.chPackets = nil
				if sched.chFunc == nil {
					break loop
				}
				continue
			}
			routine.Try(func() { Process(pack) }, nil)
		case <-ticker.C:
			timer.Cron()
		}
	}
}

func (sched*Scheduler)Stop()  {
	
}