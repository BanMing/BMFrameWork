package constant

import (
	"soccer/internal/config"
	"soccer/internal/core"
)

const DefaultSplit = "_"
const GrowthNum = 100000
const GrowthNumLen = 5

const (
	MinRoleId = 10000 * GrowthNum
)

func GetGrowthIdOnRoleId(roleId int64) int32 {
	return int32(roleId % GrowthNum)
}

func IsRobot(roleId int64) bool {
	return roleId < MinRoleId
}

func IsPlayerId(roleId int64) bool {
	return roleId > MinRoleId
}

func GetGrowthIDByRoleId(roleId int64) string {
	if roleId < MinRoleId {
		return ""
	}

	str := core.Sprintf("%d", roleId)
	return str[len(str)-5:]
}

func IsMine(roleId int64) bool {
	if GetGrowthIdOnRoleId(roleId) == config.ServerId() {
		return true
	}
	return false
}

func LoginAccount(accountId string) string {
	return core.Sprintf("login:Account:%s", accountId)
}
