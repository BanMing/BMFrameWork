// Package tcp
// @Author:BanMing 
// @Date  :6/5/2021 11:34 PM

package tcp

import (
	"bmserver/core/coroutine"
	"bmserver/core/network/session"
	packet2 "bmserver/core/packet"
	"bmserver/core/routine"
	"bmserver/core/scheduler"
	"bmserver/message"
	"bufio"
	"encoding/binary"
	"fmt"
	"github.com/golang/protobuf/proto"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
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
	chWrite chan *packet2.SendMessage // 写通道
	breader *bufio.Reader             // 读缓冲
	state   int32                     // 状态
	sid     uint32                    // 唯一标识
	coder   Codec                     // 消息编解码
	client  *TCPClient                // 作为客户端连接时，使用

	userSession *session.Session
	handler     session.SessionHandler // 接收到一个消息包给上层处理
	maxRecvSize uint32                 // 单个包最大收包大小（<=0无限制）
	maxRecvNum  uint16                 // 每秒最大收包数量(<=0无限制)
	curRecvTime int64                  // 收包时间
	curRecvNum  uint16                 // 当前收包数量
	isProcess   bool
	routine     *coroutine.Coroutine
}

func newTCPSession(conn net.Conn, coder Codec, handler session.SessionHandler, maxRecvSize uint32, maxRecvNum uint16, isProcess bool, wQueLen, rQueLen int) *TCPSession {
	tcpSession := &TCPSession{
		conn:    conn,
		chWrite: make(chan *packet2.SendMessage, wQueLen),
		breader: bufio.NewReader(conn),
		state:   TCP_AVAI,
		sid:     atomic.AddUint32(&sessionId, 1),
		coder:   coder,
		handler: handler,

		maxRecvSize: maxRecvSize,
		maxRecvNum:  maxRecvNum,
		routine:     nil,
	}

	tcpSession.userSession = session.NewSession(tcpSession)
	sessions.Store(tcpSession.sid, tcpSession)
	tcpSession.isProcess = isProcess

	if tcpSession.isProcess {
		routine := coroutine.NewCoroutine(rQueLen, int64(tcpSession.sid))
		tcpSession.SetRoutine(routine)
	}
	return tcpSession

}

// Private Method

func (session *TCPSession) isConnected() bool {
	return atomic.LoadInt32(&session.state) == TCP_AVAI
}

func (session *TCPSession) write() {
loop:
	for {
		select {
		case msg, ok := <-session.chWrite:
			if !ok {
				logger.Debugf("session:%d write is closed", session.sid)
				break loop
			}
			payload, err := msg.Serialize()
			if err != nil {
				logger.Errorf("session:%d serialize msg %d failed:%s", session.sid, msg.MsgId, err)
			}
			data := session.coder.Encode(msg.MsgId, payload)

			_, errWrite := session.conn.Write(data)
			if errWrite != nil {
				logger.Errorf("session:%d wirte err:%v", session.sid, errWrite)
				break loop
			}
		}
	}
	session.Close()
}

func (session *TCPSession) read(heartbeat time.Duration) {
	var head [MsgHeadSize]byte
	content := make([]byte, bufferSize)
	for {
		session.conn.SetReadDeadline(time.Now().Add(time.Second * heartbeat))
		if _, err := io.ReadFull(session.breader, head[:]); err != nil {
			if err != io.EOF {
				logger.Warnf("session:%d read head is not io.EOF err:%s", session.sid, err)
			}
			logger.Debugf("session:%d read is closed ,err:%s", session.sid, err)
			break
		}

		size := binary.BigEndian.Uint32(head[:])
		if size > session.maxRecvSize && session.maxRecvSize > 0 {
			logger.Warnf("session:%d size too big: %d addr=%s", session.sid, size, session.RemoteAddr())
			break
		}
		if session.curRecvNum > session.maxRecvNum && session.maxRecvNum > 0 {
			logger.Warnf("session:%d recv too many msg: %d ,addr=%s", session.sid, session.curRecvNum, session.RemoteAddr())
			break
		}

		if size < MsgIdSize {
			logger.Errorf("session:%d msg size too small:%d,addr=%s", session.sid, size, session.RemoteAddr())
			break
		}

		if size > uint32(len(content)) {
			content = make([]byte, size)
		}

		if _, err := io.ReadFull(session.breader, content[:size]); err != nil {
			if err != io.EOF {
				logger.Warnf("session:%d read data err:%s, addr=%s", session.sid, err, session.RemoteAddr())
			}
			break
		}
		pack, err := session.coder.Decode(content[:size])
		if err != nil {
			logger.Warnf("session:%d decode data err:%s,addr=%s", session.sid, err, session.RemoteAddr())
			return
		}

		if pack == packet2.EmptyRecvPack {
			continue
		}

		if session.curRecvTime != time.Now().Unix() {
			session.curRecvTime = time.Now().Unix()
			session.curRecvNum = 0
		}
		session.curRecvNum++
		pack.Session = session.userSession

		// 心跳直接回复
		//if msg, ok := pack.Payload.(*message.ReqHeartbeat); ok {
		//	response := &message.ResHeartbeat{Uid: msg.Uid, ServerUnixTime: time.Now().Unix() * 1000}
		//	s.Send(message.MSGID_ResHeartbeatE, response)
		//	continue
		//}

		if session.routine != nil {
			// 自身逻辑线程处理
			session.routine.PushPacket(&pack)
		} else {
			// 主线程处理
			scheduler.PushPacket(&pack)
		}
	}
	session.Close()
}

func (session *TCPSession) send(msg *packet2.SendMessage) error {
	if !session.isConnected() {
		return fmt.Errorf("session is closed:%s", session.RemoteAddr().String())
	}

	if len(session.chWrite) >= cap(session.chWrite) {
		logger.Warnf("send buffer excced,session %s close", session.RemoteAddr())

		// 立即断开 走重连的流程
		session.Close()
		return fmt.Errorf("send buffer excced: %s", session.RemoteAddr())
	}

	routine.Try(func() {
		session.chWrite <- msg
	}, nil)

	return nil
}

//  Public Method

func (session *TCPSession) TCPClient() *TCPClient {
	return session.client
}

func (session *TCPSession) SetRoutine(routine *coroutine.Coroutine) {
	session.routine = routine
}

func (session *TCPSession) RemoteAddr() net.Addr { return session.conn.RemoteAddr() }

func (session *TCPSession) Close() error {
	if !atomic.CompareAndSwapInt32(&session.state, TCP_AVAI, TCP_STOP) {
		return ErrDupClosed
	}

	sessions.Delete(session.sid)
	close(session.chWrite)

	if session.routine != nil {
		session.routine.PushTask(func() {
			session.handler.OnSessionClose(session.userSession)
		}, false)
		if session.isProcess {
			session.routine.Close()
		}
		session.routine = nil
	} else {
		scheduler.PushTask(func() {
			session.handler.OnSessionClose(session.userSession)
		})
	}

	return session.conn.Close()
}

func (session *TCPSession) Send(msgid int32, pbmsg proto.Message) error {
	return session.send(&packet2.SendMessage{MsgId: msgid, Payload: pbmsg})
}

func (session *TCPSession) SendData(msgid message.MSGID, data []byte) error {
	return session.send(&packet2.SendMessage{MsgId: int32(msgid), Payload: data})
}

func (session *TCPSession) SendDataNotEncode(msgid message.MSGID, data []byte) error {
	// 暂时未实现
	return nil
}
