// Package tcp
// @Author:BanMing 
// @Date  :6/5/2021 11:34 PM

package tcp

import (
	"bmserver/core/network/packet"
	"bmserver/core/network/session"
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
	client  *TCPClient

	userSession *session.Session
	handler     SessionHandler
	maxRecvSize uint32
	maxRecvNum  uint16
	curRecvTime int64
	curRecvNum  uint16
	isProcess   bool
	routine     *coroutine.Coroutine
}

func (session *TCPSession) Close() error {

}
