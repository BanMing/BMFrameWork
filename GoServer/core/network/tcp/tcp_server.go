// Package tcp
// @Author:BanMing
// @Date  :5/31/2021 9:39 PM

package tcp

import (
	"bmserver/core/parser"
	"bmserver/core/routine"
	"bmserver/core/session"
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"time"
)

type TCPServer struct {
	sid          uint32       // 唯一标识userSession
	listener     net.Listener // 监听器
	state        int32        // 状态
	addr         string       // 监听地址
	heartbeat    int64        // 心跳超时时间
	codecFactory func() parser.ProtoParser
}

func (server *TCPServer) Close() error {
	if !atomic.CompareAndSwapInt32(&server.state, TCP_AVAI, TCP_STOP) {
		return ErrDupClosed
	}

	clients.Delete(server.sid)
	return server.listener.Close()
}

func StartTcpServer(addr string, handler session.SessionHandler, heartbeat int64, maxRecvSize uint32, maxRecvNum uint16, isProcess bool) error {
	return StartTcpProcessServer(addr, handler, heartbeat, maxRecvSize, maxRecvNum, isProcess, WriteQueLen, ReadQueLen)
}

func StartTcpProcessServer(addr string, handler session.SessionHandler, heartbeat int64, maxRecvSize uint32, maxRecvNum uint16, isProcess bool, wQueLen, rQueLen int) error {
	if handler == nil {
		return fmt.Errorf("SessionHandler can not be nil")
	}

	lc := net.ListenConfig{KeepAlive: -1}
	listen, err := lc.Listen(context.Background(), "tcp4", addr)
	if err != nil {
		fmt.Errorf("tcp listen on %s failed,errstr:#{err.Error()}")
	}
	tcpServer := &TCPServer{
		sid:       atomic.AddUint32(&serverId, 1),
		listener:  listen,
		state:     TCP_AVAI,
		heartbeat: heartbeat,
	}
	servers.Store(tcpServer.sid, tcpServer)

	// check availability
	if wQueLen <= 0 {
		wQueLen = WriteQueLen
	}

	if rQueLen <= 0 {
		rQueLen = ReadQueLen
	}

	routine.Go(func() {
		tcpServer.start(handler, maxRecvSize, maxRecvNum, isProcess, wQueLen, rQueLen)
	})

	fmt.Println("Start Tcp Server...")
	return nil
}

func (server *TCPServer) start(handler session.SessionHandler, maxRecvSize uint32, maxRecvNum uint16, isProcess bool, wQueLen, rQueLen int) {
	for {
		conn, err := server.listener.Accept()
		if err != nil {
			logger.Warnf("tcp accept failed:%s", err.Error())
			break
		}

		tcpSession := newTCPSession(conn, server.codecFactory(), handler, maxRecvSize, maxRecvNum, isProcess, wQueLen, rQueLen)
		routine.Go(func() {
			tcpSession.read(time.Duration(server.heartbeat))
		})
		routine.Go(func() {
			tcpSession.write()
		})
	}
	server.Close()
}
