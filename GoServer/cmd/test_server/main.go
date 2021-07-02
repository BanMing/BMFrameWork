package main

import (
	"bmserver/core/network/tcp"
	"fmt"
)

func main() {
	testSessionHandler := NewTestSessionHandler()
	err := tcp.StartTcpServer("", testSessionHandler, 10, 500, 500, true)
	if err != nil {
		fmt.Println(err)
	}
}
