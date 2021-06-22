// Package proto
// @Author:BanMing 
// @Date  :6/19/2021 5:28 PM

package proto

import (
	"bmserver/core/network/packet"
	"encoding/binary"
	"reflect"
)

const (
	MsgHeadSize = 4 //消息长度
	MsgIdSize   = 2 //消息Id
)

type ProtoMsgParser struct {
	littleEndian bool
	msgSizeLen   int
	msgIdLen     int
}

func NewProtoMsgParser(littleEndian bool) *ProtoMsgParser {
	return &ProtoMsgParser{littleEndian: littleEndian}
}

func (receiver *ProtoMsgParser) Encode(packet packet.BasePacket) []byte {
	dataLen := len(packet.Data())
	msg := make([]byte, receiver.msgSizeLen+receiver.msgIdLen+dataLen)

	if receiver.littleEndian {
		binary.LittleEndian.PutUint32(msg, uint32(MsgIdSize+dataLen))
		binary.LittleEndian.PutUint16(msg[MsgHeadSize:], uint16(packet.MsgId()))
	} else {
		binary.BigEndian.PutUint32(msg, uint32(MsgIdSize+dataLen))
		binary.BigEndian.PutUint16(msg[MsgHeadSize:], uint16(packet.MsgId()))
	}

	copy(msg[MsgIdSize+MsgHeadSize:], packet.Data())

	return msg
}

func (receiver *ProtoMsgParser) Decode(data []byte) (packet.BasePacket, error) {
	if receiver.littleEndian {
	} else {
		msgId := binary.BigEndian.Uint16(data)
		size := len(data)
		var buf = make([]byte, size-MsgIdSize)
		copy(buf, data[MsgIdSize:])

		reflect.New(h.typ).Interface().(proto.Message)

		var packet = &ProtoPacket{
			msgId: int32(msgId),
			data:  buf,
			Msg:,
		}
	}
}
