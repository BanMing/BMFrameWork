// Package route
// @Author:BanMing 
// @Date  :6/6/2021 12:29 AM

package route

import (
	"bmserver/message"

	"reflect"

	"github.com/golang/protobuf/proto"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

// 消息ID对应的回调处理函数
var handlers = [message.MSGID_MAX_COUNT]LogicHandler{}

// 注册消息回调函数
func register(msgid int32, handler HandlerFunc, payload proto.Message, isRaw ...bool) {
	if int(msgid) >= len(handlers) {
		log.Errorf("消息ID超出范围: 最大值=%d, 当前值=%d, ID=%d", len(handlers), int(msgid), msgid)
		return
	}

	if handler == nil {
		log.Error("消息处理函数不可为空")
		return
	}

	// 检查是都已经注册
	if h := handlers[msgid]; h.fn != nil {
		log.Errorf("消息ID已经注册：%d", msgid)
		return
	}

	keepRaw := len(isRaw) > 0 && isRaw[0]
	payloadType := reflect.TypeOf(payload)
	if payloadType.Kind() != reflect.Ptr {
		log.Errorf("消息类型必须为一个指针：%d", msgid)
		return
	}
	handlers[msgid] = LogicHandler{msgid: msgid, fn: handler, typ: payloadType.Elem(), raw: keepRaw}
	log.Infof("注册消息：MsgID=%d", msgid)
}

func Register(msgid int32, handler HandlerFunc, payload proto.Message) {
	register(msgid, handler, payload)
}

// 注册消息处理函数
func RegisterTable(table []Stub) {
	for _, item := range table {
		register(item.MsgId, item.Handler, item.Payload)
	}
}

// 注册转发消息和透传函数
func RegisterForward(table []Stub, handlerFunc HandlerFunc) {
	for _, item := range table {
		register(item.MsgId, handlerFunc, item.Payload, true)
	}
}

func UnRegister(msgid int32) {
	if int(msgid) >= len(handlers) {
		log.Errorf("消息ID大于65535 ： %d", msgid)
		return
	}

	handlers[msgid] = LogicHandler{}
}

// 获得消息ID对应的处理器函数
func FindHandler(msgId int32) (*LogicHandler, error) {
	if int(msgId) > len(handlers) {
		return nil, errors.Errorf("message id over range: %d", msgId)
	}

	if h := handlers[msgId]; h.fn == nil {
		return nil, errors.Errorf("handler not found: %d", msgId)
	}

	return &handlers[msgId], nil
}

func NewTestHandler(msgId int32) (*LogicHandler, error) {
	return &LogicHandler{msgid: msgId}, nil
}
