// Package parser
// @Author:BanMing 
// @Date  :6/27/2021 7:44 PM

package parser

import (
	"bmserver/core/packet"
	"bmserver/core/route"
	"encoding/binary"
	"fmt"
	"github.com/golang/protobuf/proto"
)

type ProtoParser struct {
	littleEndian bool
}

func (p ProtoParser) Encode(sendMsg packet.SendMessage) []byte {

	msgDatas, _ := proto.Marshal(sendMsg.Payload.(proto.Message))
	dataLen := len(msgDatas)
	msg := make([]byte, packet.MsgIdSize+packet.MsgHeadSize+dataLen)

	if p.littleEndian {
		binary.LittleEndian.PutUint32(msg, uint32(packet.MsgIdSize+dataLen))
		binary.LittleEndian.PutUint16(msg[packet.MsgHeadSize:], uint16(sendMsg.MsgId))
	} else {
		binary.BigEndian.PutUint32(msg, uint32(packet.MsgIdSize+dataLen))
		binary.BigEndian.PutUint16(msg[packet.MsgHeadSize:], uint16(sendMsg.MsgId))
	}

	copy(msg[packet.MsgIdSize+packet.MsgHeadSize:], msgDatas)

	return msg
}

func (p ProtoParser) Decode(data []byte) (packet.RecvMessage, error) {
	msgId := int32(0)
	if p.littleEndian {
		msgId = int32(binary.LittleEndian.Uint16(data))
	} else {
		msgId = int32(binary.BigEndian.Uint16(data))
	}

	handler, err := route.FindHandler(msgId)
	if err != nil {
		return packet.EmptyRecvPack, err
	}

	pbMsg := handler.Instance()
	if err1 := proto.Unmarshal(data[packet.MsgIdSize:], pbMsg); err1 != nil {
		return packet.EmptyRecvPack, fmt.Errorf("解码错误: MsgId=%d, Length=%v Error=%v", msgId, len(data[packet.MsgIdSize:]), err1)
	}

	return packet.RecvMessage{Handler: handler, Payload: pbMsg}, nil
}
