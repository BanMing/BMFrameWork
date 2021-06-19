// Package proto
// @Author:BanMing 
// @Date  :6/19/2021 5:28 PM

package proto

import (
	"bmserver/core/network/packet"
	"encoding/binary"
)

const (
	MsgHeadSize = 4 //消息长度
	MsgIdSize   = 2 //消息Id
)
type ProtoMsgParser struct {
	msgIdLen     int
}

func NewProtoMsgParser(littleEndian bool) *ProtoMsgParser {
	return &ProtoMsgParser{littleEndian: littleEndian}
}

func (receiver *ProtoMsgParser) Encode(packet packet.BasePacket) []byte {
	panic("implement me")
	msg := make([]byte, receiver.msgSizeLen+receiver.msgIdLen+len(packet.Data()))
	if receiver.littleEndian {
binary.LittleEndian.PutUint32()
	}
}

func (receiver *ProtoMsgParser) Decode(data []byte) (packet.BasePacket, error) {
	panic("implement me")
}
