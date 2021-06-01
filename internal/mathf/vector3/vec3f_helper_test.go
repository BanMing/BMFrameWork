package vector3

import (
	"fmt"
	"testing"
)

func TestVec3fHorizonAngle(t *testing.T) {
	fmt.Println(Vec3fHorizonAngle(Vec3f{1, 0, 0}))
	fmt.Println(Vec3fHorizonAngle(Vec3f{0, 0, 1}))
	fmt.Println(Vec3fHorizonAngle(Vec3f{1, 0, 1}))

	fmt.Println(Vec3fHorizonAngle(Vec3f{-1, 0, 0}))
	fmt.Println(Vec3fHorizonAngle(Vec3f{0, 0, -1}))
	fmt.Println(Vec3fHorizonAngle(Vec3f{-1, 0, -1}))
}
