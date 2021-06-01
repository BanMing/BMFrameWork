package nsq

import (
	"time"

	"soccer/internal/core/net"
	"soccer/internal/core/scheduler"

	"github.com/nsqio/go-nsq"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
)

var (
	Consumer = &consumer{}
	coder    = net.OrdinaryCodecFactory()
	logger   = logrus.WithField("component", "nsq")
)

// 消费者
type consumer struct{}

//处理消息
func (c *consumer) HandleMessage(msg *nsq.Message) error {
	// 解析消息
	if msg == nil || len(msg.Body) <= 4 {
		errs := errors.New("nsq receiver msg error!")
		logger.Error(errs)
		return errs
	}

	pack, err := coder.Decode(msg.Body[net.MsgHeadSize:])
	if err != nil {
		logger.Errorf("nsq HandleMessage decode data err=%s", err)
		return nil
	}
	scheduler.PushPacket(pack)
	return nil
}

func InitConsumer(address string, topic string, channel string) {
	logger.Infof("nsq consumer init. addr:%s, top:%s, channel:%s", address, topic, channel)

	cfg := nsq.NewConfig()
	cfg.LookupdPollInterval = time.Second          // 设置重连时间
	c, err := nsq.NewConsumer(topic, channel, cfg) // 新建一个消费者
	if err != nil {
		panic(err)
	}
	c.SetLogger(nil, 0)    //屏蔽系统日志
	c.AddHandler(Consumer) // 添加消费者接口
	//建立NSQLookupd连接
	if err := c.ConnectToNSQD(address); err != nil {
		panic(err)
	}
}
