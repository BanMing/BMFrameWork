package mathf

import (
	"soccer/internal/core"
	"soccer/message"
)

//就一个int32倒序排序的功能...

type IntDecreaseSlice []int32

func (p IntDecreaseSlice) Len() int           { return len(p) }
func (p IntDecreaseSlice) Less(i, j int) bool { return p[i] > p[j] }
func (p IntDecreaseSlice) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

//检测分母是否为0
func Div(numerator, denominator int32) int32 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

type BattlePlayerScoreList []*message.BattleRecord_Player

func (p BattlePlayerScoreList) Len() int           { return len(p) }
func (p BattlePlayerScoreList) Less(i, j int) bool { return core.Score(p[i]) > core.Score(p[j]) }
func (p BattlePlayerScoreList) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
