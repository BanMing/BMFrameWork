// Package packet
// @Author:BanMing 
// @Date  :6/15/2021 9:01 PM

package proto

import "github.com/golang/protobuf/proto"

type ProtoPacket struct {
	msgId int32
	data  []byte
	Msg   proto.Message
}

func (packet *ProtoPacket) MsgId() int32 {
	return packet.msgId
}

func (packet *ProtoPacket) Data() []byte {
	return packet.data
}

func (packet *ProtoPacket) Message() interface{} {
	return packet.Msg
}
