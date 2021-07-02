// Package main
// @Author:BanMing
// @Date  :7/2/20212:40 PM
package main

import (
	session "bmserver/core/session"
	"fmt"
)

type TestSessionHandler struct {
	IdAdder int64
}

func NewTestSessionHandler() *TestSessionHandler {
	return &TestSessionHandler{IdAdder: 0}
}

func (t TestSessionHandler) OnSessionCreate(session *session.Session) bool {
	fmt.Println("session create")
	return true
}

func (t TestSessionHandler) OnSessionClose(session *session.Session) {
	fmt.Println("session close")
}
