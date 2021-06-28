// Package network
// @Author:BanMing 
// @Date  :5/31/2021 10:56 PM

package session

import (
	packet2 "bmserver/core/packet"
	"net"
)

type (
	sender interface {
		RemoteAddr() net.Addr
		Send(packet packet2.SendMessage) error
		SendData(data []byte) error
		Close() error
	}

	Entity interface {
		ID() int64
	}
)

type Session struct {
	sender        // 底层网络抽象
	entity Entity // 不同服务器，绑定不同的网络实体
}

func NewSession(sender sender) *Session {
	s := &Session{
		sender: sender,
	}
	return s
}

func (s *Session) SetEntity(entity Entity) { s.entity = entity }
func (s *Session) HasEntity() bool         { return s.entity != nil }
func (s *Session) Entity() Entity          { return s.entity }
func (s *Session) Sender() sender          { return s.sender }
func (s *Session) Close() error {
	s.entity = nil
	return s.sender.Close()
}
