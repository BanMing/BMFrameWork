// Package network
// @Author:BanMing
// @Date  :6/27/2021 7:36 PM

package packet

import (
	"bmserver/core/route"
	"bmserver/core/session"

	"github.com/golang/protobuf/proto"
)

type RecvPacket struct {
	Session *session.Session
	Handler *route.LogicHandler
	// bytes [] or proto.message
	Payload proto.Message
}

var EmptyRecvPack = RecvPacket{}
