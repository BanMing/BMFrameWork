// Package tcp
// @Author:BanMing 
// @Date  :5/31/2021 9:41 PM

package tcp

import (
	"bmserver/core/network/session"
	"bmserver/core/packet"
	"bmserver/core/parser"
	"bmserver/core/routine"
	"bmserver/core/scheduler"
	"fmt"
	"github.com/golang/protobuf/proto"
	"net"
	"sync/atomic"
	"time"
)

type TCPClient struct {
	session    *TCPSession
	state      int32                    // 状态
	addr       string                   // 对端地址
	handler    session.SessionHandler   // 消息处理器
	cid        uint32                   // 唯一标识
	msgParser  func() parser.BaseParser // 消息编解码
	heartClose chan struct{}            // 心跳退出信号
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

func StartTcpClient(addr string, handler session.SessionHandler, parser func() parser.BaseParser) (*TCPClient, error) {
	if handler == nil {
		return nil, fmt.Errorf("session handler can not be nil")
	}

	client := &TCPClient{
		state:      TCP_AVAI,
		addr:       addr,
		handler:    handler,
		cid:        atomic.AddUint32(&clientId, 1),
		msgParser:  parser,
		heartClose: make(chan struct{}),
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

	tcpSession := newTCPSession(conn, client.msgParser(), client.handler, 0, 0, false, WriteCap, ReadCap)
	client.session = tcpSession
	tcpSession.client = client
	scheduler.PushTask(func() { client.handler.OnSessionCreate(tcpSession.userSession) })
	routine.Go(func() { client.session.read(ReadTimeOut) })
	routine.Go(func() { client.session.write() })
	return
}

func (client *TCPClient) heartbeat() {
//	t := time.NewTicker(1 * time.Second)
//	p := &message.ReqHeartbeat{}
//	defer t.Stop()
//loop:
//	for
//	{
//		select {
//		case <-client.heartClose:
//			break loop
//		case <-t.C:
//			if !client.isRunning() {
//				break loop
//			}
//			client.Send(message.MSGID_MAX_COUNT, p)
//		}
//	}
//	logger.Infof("远程服务器心跳线程退出，Add=%s", client.addr)
}

func (client *TCPClient) Reconnect() {
	if !client.isRunning() {
		return
	}

	client.connect()
}

func (client *TCPClient) Send(msgId int32, pbmsg proto.Message) error {
	if !client.isRunning() {
		return fmt.Errorf("client:%d is not running", client.cid)
	}
	sess := client.session
	if sess != nil {
		return sess.Send(packet.SendMessage{MsgId: msgId, Payload: pbmsg})
	}
	return fmt.Errorf("client:%d session is nil", client.cid)
}

func (client *TCPClient) RemoteAddr() net.Addr {
	return client.session.RemoteAddr()
}

func (client *TCPClient) Addr() string {
	return client.addr
}

func (client *TCPClient) Session() *session.Session {
	return client.session.userSession
}

type Role struct {
	Id int64
}

func (role *Role) ID() int64 {
	return role.Id
}

func (client *TCPClient) SetEntity(roleId int64) {
	role := &Role{Id: roleId}
	if client.session != nil {
		client.session.userSession.SetEntity(role)
	}
}

func (client *TCPClient) GetEntity() int64 {
	if client.session == nil || client.session.userSession == nil || client.session.userSession.Entity() == nil {
		return 0
	}
	return client.session.userSession.Entity().ID()
}
