// Package session
// @Author:BanMing 
// @Date  :5/31/2021 11:20 PM

package session

type SessionHandler interface {
	OnSessionCreate(session *Session) bool
	OnSessionClose(session *Session)
}
