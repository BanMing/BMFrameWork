package nsq

import (
	"fmt"

	"soccer/internal/core/packet"
	"soccer/message"

	"github.com/golang/protobuf/proto"
	"github.com/nsqio/go-nsq"
)

var Producer *nsq.Producer

// 初始化生产者
func InitProducer(addr string) {
	logger.Infoln("nsq producer init. addr:%s", addr)
	var err error
	Producer, err = nsq.NewProducer(addr, nsq.NewConfig())
	if err != nil {
		panic(err)
	}
}

func PublishMsg(topic string, msgid message.MSGID, pbmsg proto.Message) error {
	packet := packet.SendMessage{MsgID: msgid, Payload: pbmsg}
	payload, err := packet.Serialize()
	if err != nil {
		return fmt.Errorf("nsq PublishMsg serialize msg:%d failed:%s", msgid, err)
	}
	data := coder.Encode(msgid, payload)
	return Publish(topic, data)
}

//发布消息
func Publish(topic string, data []byte) error {
	if Producer == nil {
		return fmt.Errorf("producer is nil")
	}

	if data == nil || string(data) == "" { //不能发布空串，否则会导致error
		return nil
	}
	return Producer.Publish(topic, data) // 发布消息
}

func ProducerStop() {
	logger.Infoln("nsq producer stop!!!")
	Producer.Stop()
}
