// Package message
// @Author:BanMing 
// @Date  :5/31/2021 10:58 PM

package packet

type BasePacket interface {
	MsgId() int32
	Data() []byte
	Message() interface{}
}
