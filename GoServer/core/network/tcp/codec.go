// Package tcp
// @Author:BanMing 
// @Date  :5/31/2021 10:01 PM

package tcp

import (
	"bmserver/core/network/packet"
	"bmserver/core/route"
	"bmserver/message"
	"encoding/binary"
	"fmt"
	"github.com/golang/protobuf/proto"
)

var OrdinaryCodecFactory = func() Codec { return NewOrdinaryCoder() }
var OrdinaryCodecErrorNotClose = func() Codec { return NewOrdinaryCoderErrorNotClose() }
var BattleUdpCodecFactory = func() Codec { return NewBattleCoder() }
var RobotCodecFactory = func() Codec { return NewRobotCoder() }

type Codec interface {
	Encode(msgid message.MSGID, payload []byte) []byte
	Decode(data []byte) (packet.RecvMessage, error)
}

type OrdinaryCoder struct {
	decErrNotClose bool
}

func NewOrdinaryCoder() *OrdinaryCoder {
	return &OrdinaryCoder{}
}

func NewOrdinaryCoderErrorNotClose() *OrdinaryCoder {
	return &OrdinaryCoder{decErrNotClose: true}
}

func (OrdinaryCoder) Encode(msgid message.MSGID, payload []byte) []byte {
	data := make([]byte, MsgHeadSize+MsgIdSize+len(payload))
	binary.BigEndian.PutUint32(data, uint32(MsgIdSize+len(payload)))
	binary.BigEndian.PutUint16(data[MsgHeadSize:], uint16(msgid))
	copy(data[MsgIdSize+MsgHeadSize:], payload)
	return data
}

func (o OrdinaryCoder) Decode(data []byte) (packet.RecvMessage, error) {
	msgid := binary.BigEndian.Uint16(data[0:MsgIdSize])
	handler, err := route.FindHandler(int32(msgid))
	if err != nil {
		return packet.EmptyRecvPack, err
	}

	size := len(data)
	if handler.IsRaw() {
		// todo 优化 内存池
		var buf = make([]byte, size-MsgIdSize)
		copy(buf, data[MsgIdSize:])
		var pbMsg = &message.RawMessage{
			Msgid:   int32(msgid),
			Payload: buf,
		}
		return packet.RecvMessage{Handler: handler, Payload: pbMsg}, nil
	} else {
		//// todo 可以考虑复用对象
		//// 帧消息特殊处理
		//if msgid == uint16(message.MSGID_ClientOperateE) || msgid == uint16(message.MSGID_ReqFrameE) {
		//	buff := make([]byte, len(data)-MsgIdSize)
		//	copy(buff, data[MsgIdSize:])
		//	msg := &message.BytesBuffer{Buffer: buff}
		//
		//	return packet.RecvMessage{Handler: handler, Payload: msg}, nil
		//}

		pbMsg := handler.Instance()
		pbbuf := proto.NewBuffer(data[MsgIdSize:])
		if err := pbbuf.Unmarshal(pbMsg); err != nil {
			if o.decErrNotClose {
				return packet.EmptyRecvPack, nil
			} else {
				return packet.EmptyRecvPack, fmt.Errorf("解码错误: MsgId=%d, Length=%v Error=%v", msgid, size-MsgIdSize, err)
			}

		}

		return packet.RecvMessage{Handler: handler, Payload: pbMsg}, nil
	}

}


type BattleCoder struct {
}

func NewBattleCoder() *BattleCoder {
	return &BattleCoder{}
}

func (BattleCoder) Encode(msgid message.MSGID, payload []byte) []byte {
	data := make([]byte, MsgHeadSize+MsgIdSize+len(payload))
	binary.BigEndian.PutUint32(data, uint32(MsgIdSize+len(payload)))
	binary.BigEndian.PutUint16(data[MsgHeadSize:], uint16(msgid))
	copy(data[MsgHeadSize+MsgIdSize:], payload)
	return data
}

func (BattleCoder) Decode(data []byte) (packet.RecvMessage, error) {
	msgid := binary.BigEndian.Uint16(data[0:MsgIdSize])
	handler, err := route.FindHandler(int32(msgid))
	if err != nil {
		return packet.RecvMessage{}, err
	}

	buff := make([]byte, len(data)-MsgIdSize)
	copy(buff, data[MsgIdSize:])
	msg := &message.BytesBuffer{Buffer: buff}

	return packet.RecvMessage{Handler: handler, Payload: msg}, nil
}

type TestBattleCoder struct {
}

func NewTestBattleCoder() *TestBattleCoder {
	return &TestBattleCoder{}
}

// 模拟客户端
func (TestBattleCoder) Encode(msgid message.MSGID, payload []byte) []byte {
	data := make([]byte, MsgIdSize+len(payload))
	binary.BigEndian.PutUint16(data[0:], uint16(msgid))
	copy(data[MsgIdSize:], payload)
	return data
}

func (TestBattleCoder) Decode(data []byte) (packet.RecvMessage, error) {
	binary.BigEndian.Uint32(data[0:MsgHeadSize])
	msgid := binary.BigEndian.Uint16(data[MsgHeadSize : MsgIdSize+MsgHeadSize])
	handler, err := route.FindHandler(int32(msgid))
	if err != nil {
		return packet.RecvMessage{}, err
	}

	buff := make([]byte, len(data)-MsgIdSize-MsgHeadSize)
	copy(buff, data[MsgIdSize:])
	msg := &message.BytesBuffer{Buffer: buff}

	return packet.RecvMessage{Handler: handler, Payload: msg}, nil
}

//模拟客户端
type RobotCoder struct {
}

func NewRobotCoder() *RobotCoder {
	return &RobotCoder{}
}

func (RobotCoder) Encode(msgid message.MSGID, payload []byte) []byte {
	data := make([]byte, MsgHeadSize+MsgIdSize+len(payload))
	binary.BigEndian.PutUint32(data, uint32(MsgIdSize+len(payload)))
	binary.BigEndian.PutUint16(data[MsgHeadSize:], uint16(msgid))
	copy(data[MsgHeadSize+MsgIdSize:], payload)
	return data
}

func (RobotCoder) Decode(data []byte) (packet.RecvMessage, error) {
	msgid := binary.BigEndian.Uint16(data[0:MsgIdSize])
	handler, _ := route.NewTestHandler(int32(msgid))
	buff := make([]byte, len(data)-MsgIdSize)
	copy(buff, data[MsgIdSize:])
	msg := &message.BytesBuffer{Buffer: buff}
	return packet.RecvMessage{Handler: handler, Payload: msg}, nil
}
