// Package proto
// @Author:BanMing 
// @Date  :6/19/2021 5:28 PM

package proto

import (
	"bmserver/core/network/packet"
	"bmserver/message"
	"encoding/binary"
	"fmt"
	"github.com/golang/protobuf/proto"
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
		return nil, nil
	} else {
		msgId := int32(binary.BigEndian.Uint16(data))
		if _, ok := message.ProtoMsgMap[msgId]; ok {
			pbMsg := reflect.New(message.ProtoMsgMap[msgId]).Interface().(proto.Message)
			pbbuf := proto.NewBuffer(data[MsgIdSize:])
			if err := pbbuf.Unmarshal(pbMsg); err != nil {
				return nil, fmt.Errorf("解码错误: MsgId=%d, Length=%v Error=%v", msgId, MsgIdSize, err)
			}
			packet := Packet{msgId: msgId, data: nil, msg: pbMsg}
			return &packet, nil
		} else {
			return nil, fmt.Errorf("msg id : %d  is no rigister in message map!", msgId)
		}
	}
}
