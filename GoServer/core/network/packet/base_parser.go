// Package message
// @Author:BanMing 
// @Date  :5/31/2021 10:03 PM

package packet

type BaseParser interface {
	Encode(data BasePacket) []byte
	Decode(data []byte) (BasePacket, error)
}
