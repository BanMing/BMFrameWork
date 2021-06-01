package systemservice

import (
	"soccer/internal/core"
	"soccer/message"

	"github.com/golang/protobuf/proto"
	"github.com/sirupsen/logrus"
)

// 前后端服务器都需要监听的路由表
var RouteTable = []core.Stub{
	{
		MsgID:   message.MSGID_ReqHeartbeatE,
		Handler: SystemService.heartbeat,
		Payload: new(message.ReqHeartbeat),
	},
	{
		MsgID:   message.MSGID_ResHeartbeatE,
		Handler: SystemService.Noop,
		Payload: new(message.ResHeartbeat),
	},
	{
		MsgID:   message.MSGID_Growth_ReqHeartbeatE,
		Handler: SystemService.growthHeartbeat,
		Payload: new(message.Growth_ReqHeartbeat),
	},
	{
		MsgID:   message.MSGID_RPC_ResRegisterServerE, // 想后端服务器注册服务器信息
		Handler: SystemService.Noop,
		Payload: new(message.EmptyMessage),
	},
	{
		MsgID:   message.MSGID_RPC_ReloadE, // 想后端服务器注册服务器信息
		Handler: SystemService.Reload,
		Payload: new(message.EmptyMessage),
	},
}

var TestRouteTable = []core.Stub{
	{
		MsgID:   message.MSGID_ResUdpHeartBeatE,
		Handler: SystemService.Noop,
		Payload: new(message.EmptyMessage),
	},
	{
		MsgID:   message.MSGID_FrameMsgE,
		Handler: TestFrameMsg,
		Payload: new(message.EmptyMessage),
	},
}

func TestFrameMsg(_ *core.Session, msg proto.Message) error {
	logrus.Debugf("Test Frame Msg %v", msg)
	return nil
}
