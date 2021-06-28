// Package packet
// @Author:BanMing 
// @Date  :6/27/2021 7:35 PM

package packet

import (
	"errors"
	"github.com/golang/protobuf/proto"
)

var (
	ErrUnsupportedPayload = errors.New("发送数据包不支持的Payload类型")
)

type SendMessage struct {
	MsgId int32
	// 消息可以是proto.Message或[]byte
	// 如果是[]byte表示广播消息，已经提前序列化好
	Payload    interface{}
	DontEncode bool // 是否需要encode，默认为FALSE
}

// 返回序列化后的数据
func (p *SendMessage) Serialize() ([]byte, error) {
	switch v := p.Payload.(type) {
	case []byte:
		return v, nil
	case proto.Message:
		return proto.Marshal(v)
	default:
		return nil, ErrUnsupportedPayload
	}
}
