// Package tcp
// @Author:BanMing 
// @Date  :5/31/2021 9:41 PM

package tcp

import (
	"bmserver/core/network/session"
	"bmserver/core/routine"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

type TCPClient struct {
	session      *TCPSession
	state        int32                  // 状态
	addr         string                 // 对端地址
	handler      session.SessionHandler // 消息处理器
	cid          uint32                 // 唯一标识
	codecFactory func() Codec           // 消息编解码
	heartClose   chan struct{}          // 心跳退出信号
}

func (client *TCPClient) Close() error {
	if atomic.CompareAndSwapInt32(&client.state, TCP_AVAI, TCP_STOP) {
		return ErrDupClosed
	}

	clients.Delete(client.cid)
	close(client.heartClose)
	if client.session == nil {

	}
	return client.session.Close()
}

func (client *TCPClient) isRunning() bool {
	return atomic.LoadInt32(&client.state) == TCP_AVAI
}

func StartTcpClient(addr string, handler session.SessionHandler, codecFactory func() Codec) (*TCPClient, error) {
	if handler == nil {
		return nil, fmt.Errorf("session handler can not be nil")
	}

	client := &TCPClient{
		state:        TCP_AVAI,
		addr:         addr,
		handler:      handler,
		cid:          atomic.AddUint32(&clientId, 1),
		codecFactory: codecFactory,
		heartClose:   make(chan struct{}),
	}

	clients.Store(client.cid, client)
	client.connect()
	routine.Go(func() {
		client.heartbeat()
	})
	return client, nil
}

func (client *TCPClient) connect() {
	go func() {
		_, err := client.dial()
		for err != nil {
			time.Sleep(time.Second * ReconnectInterval)
			if !client.isRunning() {
				break
			}
			_, err = client.dial()
		}
	}()
}

func (client *TCPClient) dial() (conn net.Conn, err error) {
	conn, err = net.DialTimeout("tcp4", client.addr, time.Second*DialTimeout)
	if err != nil {
		return
	}

	tcpSession := newTcpSession(conn, client.codecFactory(), client.handler, 0, 0, false, WriteCap, ReadCap)
	client.session = tcpSession
	tcpSession.client = client
	scheduler.PushTask(func() { client.handler.OnSessionCreate(tcpSession.userSession) })
	routine.Go(func() { client.session.read(ReadTimeOut) })
	routine.Go(func() { client.session.write() })
	return
}
