package nsq

import (
	"testing"
	"time"
)

func TestConsumer_HandleMessage(t *testing.T) {
	InitConsumer("192.168.40.196:4150", "test", "test-channel")
	for {
		time.Sleep(time.Second)
	}
}
