// Package packet
// @Author:BanMing 
// @Date  :6/15/2021 9:01 PM

package proto

import "github.com/golang/protobuf/proto"

type Packet struct {
	msgId int32
	data  []byte
	msg   proto.Message
}

func (packet *Packet) MsgId() int32 {
	return packet.msgId
}

func (packet *Packet) Data() []byte {
	data, _ := proto.Marshal(packet.msg)
	return data
}

func (packet *Packet) Message() interface{} {
	return packet.msg
}
