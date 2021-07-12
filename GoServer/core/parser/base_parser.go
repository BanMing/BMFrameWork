// Package message
// @Author:BanMing
// @Date  :5/31/2021 10:03 PM

package parser

import (
	"bmserver/core/packet"
)

type BaseParser interface {
	Encode(data packet.SendPacket) []byte
	Decode(data []byte) (packet.RecvPacket, error)
}
