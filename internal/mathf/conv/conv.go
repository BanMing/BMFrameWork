package conv

import (
	"soccer/internal/mathf/vector3"
	"soccer/message"
)

// 客户端和服务器float数据转化为Int32的倍率
const Float2Int = 1000000

// 客户端和服务器数据转换

// 将服务器角度转换为客户端角度
func ToPbDirection(angle float64) int32 {
	return int32(angle * Float2Int)
}

// 将客户度角度转换为服务器角度
func FromPbDirection(angle int32) float64 {
	return float64(angle) / Float2Int
}

// 将服务器原本发给客户端的float32类型转化为int32发送
func ToClientPosition(value vector3.Vec3f) *message.Vec3F {
	pos := &message.Vec3F{
		X: int32(value.X * Float2Int),
		Y: int32(value.Y * Float2Int),
		Z: int32(value.Z * Float2Int),
	}
	if pos.X < 0 {
		pos.X = -pos.X
		pos.Signmask |= 1
	}
	if pos.Y < 0 {
		pos.Y = -pos.Y
		pos.Signmask |= 1 << 1
	}
	if pos.Z < 0 {
		pos.Z = -pos.Z
		pos.Signmask |= 1 << 2
	}
	return pos
}

func FromClientPosition(f *message.Vec3F) vector3.Vec3f {
	pos := vector3.Vec3f{
		X: float32(f.X) / Float2Int,
		Y: float32(f.Y) / Float2Int,
		Z: float32(f.Z) / Float2Int,
	}
	if f.Signmask&(1) > 0 {
		pos.X = -pos.X
	}
	if f.Signmask&(1<<1) > 0 {
		pos.Y = -pos.Y
	}
	if f.Signmask&(1<<2) > 0 {
		pos.Z = -pos.Z
	}
	return pos
}

func PbFloat32ToInt(f float32) int32 {
	return int32(Float2Int * f)
}

func PbIntToFloat32(i int32) float32 {
	return float32(i) / Float2Int
}
