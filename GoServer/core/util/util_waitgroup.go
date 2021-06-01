// Package util
// @Author:BanMing 
// @Date  :6/1/2021 12:21 AM

package util

import "sync/atomic"

type WaitGroup struct {
	count int64
}

func (self *WaitGroup) Add(delta int) {
	atomic.AddInt64(&self.count, int64((delta)))
}

func (self *WaitGroup)Done()  {
	atomic.AddInt64(&self.count,-1)
}
