package nsq

import "soccer/internal/core"

func GetGrowthTopic(id int32) string {
	return core.Sprintf("Growth_%d", id)
}

func GetBattleChannel() string {
	return "battle"
}
