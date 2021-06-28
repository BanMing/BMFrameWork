// Package network
// @Author:BanMing 
// @Date  :6/27/2021 7:36 PM

package packet

import (
	"bmserver/core/network/session"
	"bmserver/core/route"
)

type RecvMessage struct {
	Session *session.Session
	Handler *route.LogicHandler
	// bytes [] or proto.message
	Payload interface{}
}

var EmptyRecvPack = RecvMessage{}
