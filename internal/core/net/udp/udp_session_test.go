package udp

import (
	"testing"
	"time"

	"soccer/internal/core"
	"soccer/internal/core/net"
	"soccer/message"
)

type clientHandler struct {
}

func (client *clientHandler) OnSessionCreate(session *core.Session) bool {
	logger.Infof("Session Create")
	return true
}

func (client *clientHandler) OnSessionClose(session *core.Session) {
	logger.Infof("Session Close")
	return
}

func BenchmarkUDP_interface(b *testing.B) {
	sess, _ := DialWithOptions("127.0.0.1:18888", net.NewBattleCoder(), &clientHandler{})

	go func() {
		err := sess.Read(time.Duration(5) * time.Second)
		logger.Warn(err)
		sess.Close()
	}()

	go func() {
		err := sess.Write()
		logger.Warn(err)
		sess.Close()
	}()

	sess.SendData(message.MSGID_ClientOperateE, []byte("hello word"))
	for i := 1; i < 10; i++ {
		sess.SendData(message.MSGID_ClientOperateE, []byte("hello word"))
		time.Sleep(1 * time.Second)
	}
	time.Sleep(12 * time.Second)
}
