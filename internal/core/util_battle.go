package core

import "soccer/message"

func IsEscape(player *message.BattleRecord_Player) bool {
	return player.Data[message.EStatisticsType_isEscape] == 1
}

func IsHungUp(player *message.BattleRecord_Player) bool {
	return player.Data[message.EStatisticsType_isHungUp] == 1
}

func BattleResult(player *message.BattleRecord_Player, msg *message.BattleRecordMsg) message.ResMatchDataStatsItem_MatchResult {
	if player.Data[message.EStatisticsType_isEscape] == 1 {
		return message.ResMatchDataStatsItem_defeat
	}
	if msg.Record.AwayScore < msg.Record.HomeScore {
		if player.Camp == message.ECamp_Home {
			return message.ResMatchDataStatsItem_vicotry
		} else {
			return message.ResMatchDataStatsItem_defeat
		}
	} else if msg.Record.AwayScore == msg.Record.HomeScore {
		return message.ResMatchDataStatsItem_draw
	} else {
		if player.Camp == message.ECamp_Home {
			return message.ResMatchDataStatsItem_defeat
		} else {
			return message.ResMatchDataStatsItem_vicotry
		}
	}
}

func IsMvp(player *message.BattleRecord_Player) bool {
	return player.Data[message.EStatisticsType_IsMvp] == 1
}

func Score(player *message.BattleRecord_Player) int32 {
	return player.Data[message.EStatisticsType_integral]
}
