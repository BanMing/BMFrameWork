package systemservice

import (
	"fmt"
	"soccer/resource/data"
	"time"

	"soccer/message"

	"soccer/internal/core"

	"github.com/golang/protobuf/proto"
	"github.com/sirupsen/logrus"
)

var SystemService = newSystemService()

type (
	ProxySession interface {
		Send(msgid message.MSGID, pbmsg proto.Message) error
	}
	systemService struct {
		logger logrus.FieldLogger

		// 匹配服务器rpc连接, 用于 "社交服 <--> 匹配服"
		// 双向多路复用, 匹配服虚拟Session的底层Sender
		// 实现需要使用实际的rpc连接进行数据交互
		//proxyServer *net.TCPClient
		proxyServer ProxySession

		socializeServer ProxySession

		// 用户Session, 前后端映射使用, 在前端服务器中
		// 存储的是实体ID对应的客户端Socket连接, 在后端
		// 服务器中, 存储实体ID与后端服务器中的虚拟Session
		sessions map[int64]*core.Session
	}
)

func newSystemService() *systemService {
	return &systemService{
		logger:   logrus.WithField("service", "system"),
		sessions: map[int64]*core.Session{},
	}
}

func (service *systemService) SetProxyServer(server ProxySession) {
	service.proxyServer = server
	service.logger.Info("系统服务设置转发服务器")
}

func (service *systemService) SetSocializeServer(server ProxySession) {
	service.socializeServer = server
	service.logger.Info("系统服务设置socialize服务器")
}

func (service *systemService) ProxyServer() ProxySession {
	return service.proxyServer
}

func (service *systemService) SocializeServer() ProxySession {
	return service.socializeServer
}

func (service *systemService) heartbeat(s *core.Session, data proto.Message) error {
	req := data.(*message.ReqHeartbeat)
	response := &message.ResHeartbeat{Uid: req.Uid, ServerUnixTime: time.Now().Unix() * 1000}
	return s.Send(message.MSGID_ResHeartbeatE, response)
}

func (service *systemService) growthHeartbeat(s *core.Session, data proto.Message) error {
	req := data.(*message.Growth_ReqHeartbeat)
	response := &message.Growth_ResHeartbeat{Uid: req.Uid, ServerUnixTime: time.Now().Unix() * 1000}
	return s.Send(message.MSGID_Growth_ResHeartbeatE, response)
}

func (service *systemService) Noop(_ *core.Session, _ proto.Message) error {
	return nil
}

func (service *systemService) Reload(_ *core.Session, _ proto.Message) error {
	data.LoadAll("assets/bin/")
	service.logger.Info("hotfix reload config ")
	return nil
}

func (service *systemService) SendMatchMsg(msgid message.MSGID, pbmsg proto.Message, targetSeverType message.EServerType, receiveId string, toClient bool) (err error) {
	defer func() {
		if err != nil {
			service.logger.Errorf("ProxyMsg err = %v\n", err)
		}
	}()

	proxy := SystemService.ProxyServer()
	if proxy == nil {
		err = fmt.Errorf("proxy is nil")
		return
	}

	payload, marshalErr := proto.Marshal(pbmsg)
	if marshalErr != nil {
		err = fmt.Errorf("proto marshal err:%v", marshalErr)
		return
	}

	return proxy.Send(message.MSGID_RPC_ProxyMessageE, &message.ProxyMessage{
		Msgid:            msgid,
		Payload:          payload,
		TargetServerType: targetSeverType,
		Receive:          receiveId,
		ToClient:         toClient,
	})
}

func (service *systemService) SendSocializeMsg(msgid message.MSGID, pbmsg proto.Message, targetSeverType message.EServerType, receiveId string, toClient bool) (err error) {
	defer func() {
		if err != nil {
			service.logger.Errorf("SendSocializeMsg err = %v\n", err)
		}
	}()

	proxy := SystemService.SocializeServer()
	if proxy == nil {
		err = fmt.Errorf("socialize is nil")
		return
	}

	payload, marshalErr := proto.Marshal(pbmsg)
	if marshalErr != nil {
		err = fmt.Errorf("proto marshal err:%v", marshalErr)
		return
	}

	return proxy.Send(message.MSGID_RPC_ProxyMessageE, &message.ProxyMessage{
		Msgid:            msgid,
		Payload:          payload,
		TargetServerType: targetSeverType,
		Receive:          receiveId,
		ToClient:         toClient,
	})
}

func (service *systemService) Broadcast(msgId message.MSGID, pbMsg proto.Message, targetSeverType message.EServerType, toClient bool, receive string) error {
	proxy := SystemService.SocializeServer()
	if proxy == nil {
		err := fmt.Errorf("socialize is nil")
		return err
	}
	payload, err := proto.Marshal(pbMsg)
	if err != nil {
		return err
	}

	msg := &message.ProxyMessageBroadcast{
		Msgid:            msgId,
		Payload:          payload,
		TargetServerType: targetSeverType,
		ToClient:         toClient,
	}
	msg.Receive = append(msg.Receive, receive)

	return proxy.Send(message.MSGID_RPC_ProxyMessageBroadCastE, msg)
}
