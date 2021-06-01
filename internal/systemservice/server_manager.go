package systemservice

import (
	"fmt"
	"math/rand"

	"soccer/message"

	"soccer/internal/core"

	"github.com/golang/protobuf/proto"
	"github.com/sirupsen/logrus"
)

var ServerManager = newServerManager()

type (
	serverInfo struct {
		info *message.ReqRegisterServer
	}

	serverManager struct {
		logger logrus.FieldLogger

		battles map[string]*core.Session
		groups  map[string]*core.Session
		growths map[string]*core.Session
		backs   map[string]*core.Session
		servers *message.ProxyServer
	}
)

func (info *serverInfo) ID() int64 { return -1 }

func newServerManager() *serverManager {
	return &serverManager{
		logger:  logrus.WithField("manager", "proxy"),
		battles: map[string]*core.Session{},
		groups:  map[string]*core.Session{},
		growths: map[string]*core.Session{},
		backs:   map[string]*core.Session{},
		servers: &message.ProxyServer{},
	}
}

func (mgr *serverManager) RegisterServerInfo(s *core.Session, data proto.Message) error {
	msg := data.(*message.ReqRegisterServer)

	id := msg.Id
	switch msg.ServerType {
	case message.EServerType_BattleServer:
		mgr.battles[id] = s
	case message.EServerType_GroupServer:
		mgr.groups[id] = s
	case message.EServerType_GrowthServer:
		mgr.growths[id] = s
	case message.EServerType_BackServer:
		mgr.backs[id] = s
	default:
		return fmt.Errorf("服务器类型不应该发送注册信息, ServerType=%s, Address=%v", msg.ServerType, s.RemoteAddr())
	}

	mgr.logger.Infof("服务器注册成功, ServerType=%s, id=%s, Address=%v, len(battles)=%d, len(groups)=%d, len(growths)=%d, len(backs)=%d,",
		msg.ServerType, msg.Id, s.RemoteAddr(), len(mgr.battles), len(mgr.groups), len(mgr.growths), len(mgr.backs))

	info := &serverInfo{info: msg}
	s.SetEntity(info)
	return s.Send(message.MSGID_RPC_ResRegisterServerE, &message.EmptyMessage{})
}

// Session断开, 这里只处理服务器
func (mgr *serverManager) OnSessionClosed(s *core.Session) *message.ReqRegisterServer {
	entity := s.Entity()
	if entity == nil {
		mgr.logger.Errorf("错误的连接 entity is nil，%v", s)
		return nil
	}

	// 不是服务器Session
	info, ok := entity.(*serverInfo)
	if !ok {
		mgr.logger.Errorf("错误的连接， 不是服务器Session %v", entity)
		return nil
	}

	id := info.info.Id
	switch info.info.ServerType {
	case message.EServerType_BattleServer:
		delete(mgr.battles, id)
	case message.EServerType_GroupServer:
		delete(mgr.groups, id)
	case message.EServerType_GrowthServer:
		delete(mgr.growths, id)
	case message.EServerType_BackServer:
		delete(mgr.backs, id)
	}

	mgr.logger.Infof("服务器断开连接, ServerType=%s, id=%s, Address=%v, len(battles)=%d, len(groups)=%d, len(growths)=%d, len(backs)=%d,",
		info.info.ServerType, info.info.Id, s.RemoteAddr(), len(mgr.battles), len(mgr.groups), len(mgr.growths), len(mgr.backs))
	return info.info
}

func (mgr *serverManager) GetBattleServerList() map[string]*core.Session {
	return mgr.battles
}

func (mgr *serverManager) GetGroupServerList() map[string]*core.Session {
	return mgr.groups
}

func (mgr *serverManager) GetGrowthServerList() map[string]*core.Session {
	return mgr.growths
}

func (mgr *serverManager) GetGroupServer(id string) *core.Session {
	return mgr.groups[id]
}

func (mgr *serverManager) GetGrowthServer(id string) *core.Session {
	return mgr.growths[id]
}

func (mgr *serverManager) GetBattleServer(id string) *core.Session {
	return mgr.battles[id]
}

func (mgr *serverManager) GetBacksServer(id string) *core.Session {
	return mgr.backs[id]
}

func (mgr *serverManager) GetRandomGroupServer() *core.Session {
	num := len(mgr.groups)
	if num <= 0 {
		return nil
	}
	randomIndex := rand.Intn(num)
	index := 0
	for _, s := range mgr.groups {
		if index == randomIndex {
			return s
		}
		index++
	}
	return nil
}

func (mgr *serverManager) GetRandomBattleServer() *core.Session {
	num := len(mgr.battles)
	if num <= 0 {
		return nil
	}
	randomIndex := rand.Intn(num)
	index := 0

	for _, s := range mgr.battles {
		if index == randomIndex {
			return s
		}
		index++
	}
	return nil
}

func (mgr *serverManager) InMineServer(serverType message.EServerType, serverId string) *core.Session {
	switch serverType {
	case message.EServerType_BattleServer:
		return mgr.battles[serverId]
	case message.EServerType_GroupServer:
		return mgr.groups[serverId]
	case message.EServerType_GrowthServer:
		return mgr.growths[serverId]
	case message.EServerType_BackServer:
		return mgr.backs[serverId]
	}
	return nil
}

// []battle, []growth, []group, []backs
func (mgr *serverManager) BuildServers() *message.ProxyServer {
	index := 0
	mgr.servers.Growths = make([]string, len(mgr.growths))
	for id := range mgr.growths {
		mgr.servers.Growths[index] = id
		index++
	}

	index = 0
	mgr.servers.Groups = make([]string, len(mgr.groups))
	for id := range mgr.groups {
		mgr.servers.Groups[index] = id
		index++
	}

	index = 0
	mgr.servers.Battles = make([]string, len(mgr.battles))
	for id := range mgr.battles {
		mgr.servers.Battles[index] = id
		index++
	}

	index = 0
	mgr.servers.Backs = make([]string, len(mgr.backs))
	for id := range mgr.backs {
		mgr.servers.Backs[index] = id
		index++
	}
	return mgr.servers
}

func (mgr *serverManager) GetServers() *message.ProxyServer {
	return mgr.servers
}

func (mgr *serverManager) BroadCastGrowth(msgid message.MSGID, data []byte) error {
	for _, s := range mgr.growths {
		s.SendData(msgid, data)
	}
	return nil
}
