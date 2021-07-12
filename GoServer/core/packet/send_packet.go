// Package packet
// @Author:BanMing 
// @Date  :6/27/2021 7:35 PM

package packet

import (
	"errors"
)

var (
	ErrUnsupportedPayload = errors.New("发送数据包不支持的Payload类型")
)

type SendPacket struct {
	MsgId int32
	// 消息可以是proto.Message或[]byte
	// 如果是[]byte表示广播消息，已经提前序列化好
	Payload    interface{}
	DontEncode bool // 是否需要encode，默认为FALSE
}

