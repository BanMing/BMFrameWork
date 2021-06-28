// Package parser
// @Author:BanMing 
// @Date  :6/27/2021 7:44 PM

package parser

import (
	"bmserver/core/packet"
	"bmserver/message"
	"encoding/binary"
	"fmt"
	"github.com/golang/protobuf/proto"
	"reflect"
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

	if _, ok := message.ProtoMsgMap[msgId]; ok {
		pbMsg := reflect.New(message.ProtoMsgMap[msgId]).Interface().(proto.Message)
		pbbuf := proto.NewBuffer(data[MsgIdSize:])
		if err := pbbuf.Unmarshal(pbMsg); err != nil {
			return nil, fmt.Errorf("解码错误: MsgId=%d, Length=%v Error=%v", msgId, MsgIdSize, err)
		}
		packet := Packet{msgId: msgId, msg: pbMsg}
		copy(packet.data, data[MsgIdSize:])
		return &packet, nil
	} else {
		return nil, fmt.Errorf("msg id : %d  is no rigister in message map!", msgId)
	}

}
