// Package scheduler
// @Author:BanMing
// @Date  :6/7/2021 11:25 PM

package scheduler

import (
	packet "bmserver/core/packet"
)

var scheduler = NewScheduler()

func Start() {
	scheduler.Start()
}

func Stop() {
	scheduler.Stop()
}

func PushTask(fn func()) {
	scheduler.PushTask(fn)
}

func PushPacket(pack *packet.RecvPacket) {
	scheduler.PushPacket(pack)
}
