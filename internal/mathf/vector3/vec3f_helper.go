package vector3

import (
	"math"
	"soccer/internal/mathf"
)

func FromHorizonAngle(angle float64) Vec3f {
	rad := (90 - angle) * mathf.Deg2Rad
	sin, cos := math.Sincos(rad)
	v := Vec3f{
		X: float32(cos),
		Y: 0,
		Z: float32(sin),
	}

	return v
}

// 通过水平矢量计算水平方向角
func Vec3fHorizonAngle(v Vec3f) float64 {
	if !mathf.IsEqualZero32(v.Y) {
		logger.Error("传入向量不是一个水平方向向量")
		return 0
	}

	if mathf.IsEqual32(SqrMagnitude(v), 0, mathf.SqrEpsilon) {
		logger.Error("传入向量是一个零向量")
		return 0
	}

	outAngle := math.Atan2(float64(v.X), float64(v.Z))
	outAngle = mathf.Angle360(outAngle * mathf.Rad2Deg)

	return outAngle
}

// 水平距离
func HorizonDistance(p0, p1 Vec3f) float32 {
	return Magnitude(SubHorizon(p1, p0))
}

// 忽略Y坐标相减
func SubHorizon(l, r Vec3f) Vec3f {
	return Vec3f{
		X: l.X - r.X,
		Y: 0,
		Z: l.Z - r.Z,
	}
}
