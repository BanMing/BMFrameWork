// Package network
// @Author:BanMing 
// @Date  :5/31/2021 10:56 PM

package session

import (
	"github.com/golang/protobuf/proto"
	"net"
)

type (
	ISender interface {
		RemoteAddr() net.Addr
		Send(msgId int32, msg proto.Message) error
		SendData(msgId int32, data []byte) error
		Close() error
	}

	Entity interface {
		ID() int64
	}
)

type Session struct {
	ISender        // 底层网络抽象
	entity  Entity // 不同服务器，绑定不同的网络实体
}

func NewSession(sender ISender) *Session {
	s := &Session{
		ISender: sender,
	}
	return s
}

func (s *Session) SetEntity(entity Entity) { s.entity = entity }
func (s *Session) HasEntity() bool         { return s.entity != nil }
func (s *Session) Entity() Entity          { return s.entity }
func (s *Session) Sender() ISender         { return s.ISender }
func (s *Session) Close() error {
	s.entity = nil
	return s.ISender.Close()
}
