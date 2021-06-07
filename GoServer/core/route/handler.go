// Package route
// @Author:BanMing 
// @Date  :6/6/2021 12:00 AM

package route

import (
	"bmserver/core/network/session"
	"fmt"
	"github.com/golang/protobuf/proto"
	"github.com/sirupsen/logrus"
	"reflect"
	"runtime/debug"
)

type (
	// 消息处理函数
	HandlerFunc func(*session.Session, proto.Message) error

	// 消息处理器
	LogicHandler struct {
		msgid int32
		fn    HandlerFunc
		typ   reflect.Type
		raw   bool
	}

	Stub struct {
		MsgId   int32
		Handler HandlerFunc
		Payload proto.Message
	}
)

// 使用反序列好的消息和玩家对应的session调用消息处理函数
func (h *LogicHandler) Handle(s *session.Session, payload proto.Message) error {
	// 防止逻辑处理过程中panic导致逻辑线程crash
	defer func() {
		if err := recover(); err != nil {
			logrus.Errorf("Handler panic : MSGID = #{h.msgid},Error=#{err}")
			fmt.Fprintln(logrus.StandardLogger().Out, string(debug.Stack()))
		}
	}()

	// logic processor
	return h.fn(s, payload)
}

// 生成一个新的消息实例
func (h *LogicHandler) Instance() proto.Message {
	return reflect.New(h.typ).Interface().(proto.Message)
}

func (h *LogicHandler) MSGID() int32 {
	return h.msgid
}

func (h *LogicHandler) IsRaw() bool {
	return h.raw
}
