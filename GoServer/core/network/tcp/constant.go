// Package tcp
// @Author:BanMing 
// @Date  :5/31/2021 9:59 PM

package tcp

import (
	"errors"
	"sync"
)

const (
	WriteQueLen = 64 //写队列长度
	ReadQueLen  = 64 //收队列长度

	bufferSize = 512 // TCP接收缓冲区大小
)

const (
	TCP_INIT = iota //待初始化
	TCP_AVAI        //可用
	TCP_STOP        //停止
)

const (
	MsgHeadSize = 4 //消息长度
	MsgIdSize   = 2 //消息Id
)

var clientId uint32
var clients sync.Map
var ErrDupClosed = errors.New("duplication close")

var serverId uint32
var servers sync.Map
