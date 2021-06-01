package core

import "soccer/message"

var AddItemSource map[message.PropResource]bool //增加道具来源

var CostItemSource map[message.PropResource]bool //消耗道具来源

func init() {
	AddItemSource = make(map[message.PropResource]bool)
	AddItemSource[message.PropResource_sale] = true                    //售卖道具获得
	AddItemSource[message.PropResource_useAdd] = true                  //使用道具获得
	AddItemSource[message.PropResource_mailAttachment] = true          //邮件获得
	AddItemSource[message.PropResource_buyGoods] = true                //购买商品获得
	AddItemSource[message.PropResource_battlePassLevelAward] = true    //通行证等级奖励
	AddItemSource[message.PropResource_roleLevelAward] = true          //经理人等级奖励
	AddItemSource[message.PropResource_systemAdd] = true               //系统添加（GM）
	AddItemSource[message.PropResource_battleAdd] = true               //战斗比赛奖励获得
	AddItemSource[message.PropResource_runeMake] = true                //合成战术卡获得
	AddItemSource[message.PropResource_runeDel] = true                 //分解战术卡获得
	AddItemSource[message.PropResource_activityAward] = true           //活跃度奖励
	AddItemSource[message.PropResource_runeLotteryAdd] = true          //战术卡抽奖获得
	AddItemSource[message.PropResource_rookieGuideAdd] = true          //新手引导获得
	AddItemSource[message.PropResource_charge] = true                  //充值获得
	AddItemSource[message.PropResource_awardsOnline] = true            //在线奖励
	AddItemSource[message.PropResource_growthTaskAward] = true         //成长任务奖励
	AddItemSource[message.PropResource_growthLevelAward] = true        //成长等级奖励
	AddItemSource[message.PropResource_cdKey] = true                   //兑换cdKey获得
	AddItemSource[message.PropResource_gradeSeasonLevelAward] = true   //赛季排位段位奖励
	AddItemSource[message.PropResource_gradeSeasonEndAward] = true     //赛季结算奖励
	AddItemSource[message.PropResource_firstWeek] = true               //七日礼包奖励
	AddItemSource[message.PropResource_battlePassSettlement] = true    //通行证结算奖励
	AddItemSource[message.PropResource_AchAward] = true                //成就任务奖励
	AddItemSource[message.PropResource_finishDailyStageAward] = true   //完成日常关卡奖励
	AddItemSource[message.PropResource_exchangeGoods] = true           //商城兑换获得
	AddItemSource[message.PropResource_FinishBallerCertificate] = true //完后球员证书关卡奖励
	AddItemSource[message.PropResource_firstPayAward] = true           //首充奖励
	AddItemSource[message.PropResource_SerialRechargeAward] = true     //连续充值奖励
	AddItemSource[message.PropResource_treasureLotteryAdd] = true      //夺宝获得道具
	AddItemSource[message.PropResource_treasureLotteryFailAdd] = true  //夺宝扣除道具后，配置错误，未夺宝成功，返还扣除消耗
	AddItemSource[message.PropResource_treasureLotteryWeekBox] = true  //夺宝周宝箱奖励
	AddItemSource[message.PropResource_pendantDeComposing] = true      //分解挂件获得
	AddItemSource[message.PropResource_NewBieLevelAward] = true        //新手嘉年华等级奖励
	AddItemSource[message.PropResource_NewBieTaskAward] = true         //新人集训任务奖励
	AddItemSource[message.PropResource_NewBieScoreAward] = true        //新人集训积分奖励

	CostItemSource = make(map[message.PropResource]bool)
	CostItemSource[message.PropResource_useSub] = true                    //使用道具消耗
	CostItemSource[message.PropResource_buyGoodsCost] = true              //购买商品消耗
	CostItemSource[message.PropResource_buyBattlePassCost] = true         //购买通行证消耗
	CostItemSource[message.PropResource_autoUse] = true                   //自动使用消耗
	CostItemSource[message.PropResource_teamPose] = true                  //购买组队姿势消耗
	CostItemSource[message.PropResource_card] = true                      //购买名片消耗
	CostItemSource[message.PropResource_dataTrace] = true                 //购买数据追踪消耗
	CostItemSource[message.PropResource_runeMakeCost] = true              //合成战术卡消耗
	CostItemSource[message.PropResource_runeDelCost] = true               //分解战术卡消耗
	CostItemSource[message.PropResource_unlockRuneHole] = true            //解锁战术卡孔消耗
	CostItemSource[message.PropResource_unlockRunePage] = true            //解锁战术卡页消耗
	CostItemSource[message.PropResource_skillC] = true                    //购买技能消耗
	CostItemSource[message.PropResource_ballerUpGrade] = true             //升级球员等级消耗
	CostItemSource[message.PropResource_runeLotteryCost] = true           //战术卡抽奖消耗
	CostItemSource[message.PropResource_winPose] = true                   //购买庆祝动作消耗
	CostItemSource[message.PropResource_battlePassForceFinishTask] = true //通行证任务立即完成消耗
	CostItemSource[message.PropResource_changeNameCost] = true            //改名消耗
	CostItemSource[message.PropResource_exchangeGoodsCost] = true         //商城兑换消耗
	CostItemSource[message.PropResource_RefreshPVEDailyCost] = true       //刷新PVE日常关卡消耗
	CostItemSource[message.PropResource_treasureLotteryCost] = true       //夺宝消耗
	CostItemSource[message.PropResource_pendantResetProperty] = true      //重置挂件属性消耗

}
