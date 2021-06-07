// Package tcp
// @Author:BanMing 
// @Date  :6/5/2021 11:34 PM

package tcp

import (
	"bmserver/core/network/packet"
	"bufio"
	"net"
	"sync"
)

var sessionId uint32
var sessions sync.Map

func StopTcpSession() {
	logger.Infof("<<<sessions is stop start>>>")
	sessions.Range(func(k, v interface{}) bool {
		if s, ok := v.(*TCPSession); ok {
			s.Close()
		}
		return true
	})
	logger.Infof("<<<sessions is stop over>>>")
}

type TCPSession struct {
	conn    net.Conn
	chWrite chan *packet.MsgParser // 写通道
	breader *bufio.Reader          // 读缓冲
	state   int32
	sid     uint32
	coder   Codec

	client TCPClient
}

func (session *TCPSession) Close() error {

}
