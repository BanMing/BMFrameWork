package core

import "soccer/message"

var DataGameMode map[message.GameMode]bool //战斗结算，战斗记录时，事件生效，经验，金币等有效模式

//球员和经理人经验、金币
var ExpGoldGameMode1 map[message.GameMode]bool //战斗结算获得经验，机器人模式经验以及金币
var ExpGoldGameMode2 map[message.GameMode]bool //战斗结算获得经验，匹配，新手赛模式经验以及金币
var ExpGoldGameMode3 map[message.GameMode]bool //战斗结算获得经验，排位模式经验以及金币

var GradeScoreGameMode map[message.GameMode]bool //段位积分有效模式

var QualifyMode map[message.GameMode]bool //排位模式
var MatchMode map[message.GameMode]bool   //普通匹配模式

var MatchGameMode map[message.GameMode]bool //匹配模式

var FootballerDateMode map[message.GameMode]bool //比赛结束，添加新的比赛记录时，添加球员数据记录模式

var BattleLevelMode map[message.GameMode]bool //定级比赛模式（A/B/C）

var SelectFootballerMode map[message.GameMode]bool //需选择球员的战斗模式

func init() {
	//DataGameMode 匹配、排位、人机、新手（除自定义和小黑屋以及未知以外）
	DataGameMode = make(map[message.GameMode]bool)
	DataGameMode[message.GameMode_NORMAL_EIGHT] = true
	DataGameMode[message.GameMode_NORMAL_EIGHT_ROBOT] = true
	DataGameMode[message.GameMode_QUALIFY_EIGHT] = true
	DataGameMode[message.GameMode_QUALIFY_EIGHT_ROBOT] = true
	DataGameMode[message.GameMode_ROBOT_EIGHT] = true
	DataGameMode[message.GameMode_NOVICE_EIGHT] = true
	DataGameMode[message.GameMode_NOVICE_ROBOT] = true
	DataGameMode[message.GameMode_NOVICE_NORMAL] = true

	//战斗结束结算经验以及金币
	//战斗结算获得经验，机器人模式经验以及金币
	ExpGoldGameMode1 = make(map[message.GameMode]bool)
	ExpGoldGameMode1[message.GameMode_ROBOT_EIGHT] = true

	//战斗结算获得经验，匹配，新手赛模式经验以及金币
	ExpGoldGameMode2 = make(map[message.GameMode]bool)
	ExpGoldGameMode2[message.GameMode_NORMAL_EIGHT] = true
	ExpGoldGameMode2[message.GameMode_NORMAL_EIGHT_ROBOT] = true
	ExpGoldGameMode2[message.GameMode_NOVICE_EIGHT] = true
	ExpGoldGameMode2[message.GameMode_NOVICE_ROBOT] = true
	ExpGoldGameMode2[message.GameMode_NOVICE_NORMAL] = true
	//战斗结算获得经验，排位模式经验以及金币
	ExpGoldGameMode3 = make(map[message.GameMode]bool)
	ExpGoldGameMode3[message.GameMode_QUALIFY_EIGHT] = true
	ExpGoldGameMode3[message.GameMode_QUALIFY_EIGHT_ROBOT] = true

	//段位积分
	GradeScoreGameMode = make(map[message.GameMode]bool)
	GradeScoreGameMode[message.GameMode_QUALIFY_EIGHT] = true
	GradeScoreGameMode[message.GameMode_QUALIFY_EIGHT_ROBOT] = true

	//排位
	QualifyMode = make(map[message.GameMode]bool)
	QualifyMode[message.GameMode_QUALIFY_EIGHT] = true
	QualifyMode[message.GameMode_QUALIFY_EIGHT_ROBOT] = true

	// 普通匹配
	MatchMode = make(map[message.GameMode]bool)
	MatchMode[message.GameMode_NORMAL_EIGHT] = true
	MatchMode[message.GameMode_NORMAL_EIGHT_ROBOT] = true

	//匹配GameMode_NOVICE_NORMAL
	MatchGameMode = make(map[message.GameMode]bool)
	MatchGameMode[message.GameMode_NORMAL_EIGHT] = true
	MatchGameMode[message.GameMode_NORMAL_EIGHT_ROBOT] = true
	MatchGameMode[message.GameMode_NOVICE_EIGHT] = true
	MatchGameMode[message.GameMode_NOVICE_ROBOT] = true
	MatchGameMode[message.GameMode_NOVICE_NORMAL] = true

	//比赛结束，添加新的比赛记录时，添加球员数据记录模式
	FootballerDateMode = make(map[message.GameMode]bool)
	FootballerDateMode[message.GameMode_NORMAL_EIGHT] = true
	FootballerDateMode[message.GameMode_NORMAL_EIGHT_ROBOT] = true
	FootballerDateMode[message.GameMode_QUALIFY_EIGHT] = true
	FootballerDateMode[message.GameMode_QUALIFY_EIGHT_ROBOT] = true
	FootballerDateMode[message.GameMode_NOVICE_EIGHT] = true
	FootballerDateMode[message.GameMode_ROBOT_EIGHT] = true
	FootballerDateMode[message.GameMode_NOVICE_ROBOT] = true
	FootballerDateMode[message.GameMode_NOVICE_NORMAL] = true

	//定级比赛模式（A/B/C）
	BattleLevelMode = make(map[message.GameMode]bool)
	BattleLevelMode[message.GameMode_NOVICE_EIGHT] = true
	BattleLevelMode[message.GameMode_NORMAL_EIGHT] = true
	BattleLevelMode[message.GameMode_NORMAL_EIGHT_ROBOT] = true
	BattleLevelMode[message.GameMode_NOVICE_ROBOT] = true
	BattleLevelMode[message.GameMode_NOVICE_NORMAL] = true

	//需选择球员的战斗模式
	SelectFootballerMode = make(map[message.GameMode]bool)
	SelectFootballerMode[message.GameMode_NOVICE_EIGHT] = true
	SelectFootballerMode[message.GameMode_NORMAL_EIGHT] = true
	SelectFootballerMode[message.GameMode_NORMAL_EIGHT_ROBOT] = true
	SelectFootballerMode[message.GameMode_NOVICE_ROBOT] = true
	SelectFootballerMode[message.GameMode_QUALIFY_EIGHT] = true
	SelectFootballerMode[message.GameMode_QUALIFY_EIGHT_ROBOT] = true
	SelectFootballerMode[message.GameMode_BLACKHOUSE_EIGHT] = true
	SelectFootballerMode[message.GameMode_NOVICE_NORMAL] = true
	SelectFootballerMode[message.GameMode_FREEMATCH] = true
	SelectFootballerMode[message.GameMode_PRESSURE] = true
	SelectFootballerMode[message.GameMode_CLIENT_PRESSURE] = true
}
