// Package timer
// @Author:BanMing 
// @Date  :6/8/2021 12:11 AM

package timer

import "time"

var (
	// 时间格式
	TimeFormate string = "2006-01-02 15:04:05"
	TimeYMD     string = "2006-01-02"

	SIMPLE_DAY_FORMAT string = "20060102"
	// 时差修正 纳秒差值
	TimeFix int64
	// 服务器使用的标准时区
	Server_Location *time.Location = time.Local
)

func Sting2Unix(strTime string) int64 {
	loc, _ := time.LoadLocation("local") // 获得时区
	t, err := time.ParseInLocation("2006-01-02 15:04:05", strTime, loc)
	if err != nil {
		logger.Errorf(err.Error())
		return 0
	}
	return t.Unix()
}

func NowTime() int64 {
	return time.Now().Unix()
}

// 检测是否时间是否是同一天
func CheckOneDay(t1, t2 int64) bool {
	year1, month1, day1 := time.Unix(t1, 0).Local().Date()
	year2, month2, day2 := time.Unix(t2, 0).Local().Date()
	return year2 == year1 && month2 == month1 && day1 == day2
}

// 检测是否时间是否是同一个月
func CheckOneMonth(t1, t2 int64) bool {
	year1, month1, _ := time.Unix(t1, 0).Local().Date()
	year2, month2, _ := time.Unix(t2, 0).Local().Date()
	return year2 == year1 && month2 == month1
}

// hms 10:10:00 时分秒 当天该时分秒的时间
func GetTodayTime(hms string) int64 {
	ymd := time.Now().Format(TimeYMD)
	timeStr := ymd + " " + hms
	formatTime, _ := time.ParseInLocation(TimeFormate, timeStr, Server_Location)
	return formatTime.Unix()
}

// 以今天某个时间点判断是否跨天刷新,hms 02:00:00今天凌晨 checkTime检测时间
func CheckDayRefresh(hms string, checkTime int64) bool {
	now := NowTime()                 //当前时间
	refreshTime := GetTodayTime(hms) //今日刷新时间
	zeroPoint := GetTodayTime("00:00:00")
	durationTime := refreshTime - zeroPoint
	return CheckOneDay(checkTime-durationTime, now-durationTime)

}

func CheckMonthRefresh(day int, hms string, checkTime int64) bool {
	now := NowTime()                         //当前时间
	refreshTime := GetMonthTime(day, hms)    //本月刷新时间
	zeroPoint := GetMonthTime(1, "00:00:00") //本月1号时间
	durationTime := refreshTime - zeroPoint
	return CheckOneMonth(checkTime-durationTime, now-durationTime)
}

//获得当前月几号几点的时间(day几号，hms 02:00:00)
func GetMonthTime(day int, hms string) int64 {
	year, month, _ := time.Now().Date()
	dayTime := time.Date(year, month, day, 0, 0, 0, 0, Server_Location)
	ymd := dayTime.Format(TimeYMD)
	timeStr := ymd + " " + hms
	formatTime, _ := time.ParseInLocation(TimeFormate, timeStr, Server_Location)
	return formatTime.Unix()
}

//获得当前周，周几几点的时间
func GetWeekTime(week int, hms string) int64 {
	if week > 7 || week < 0 {
		return 0
	}
	weekDay := time.Now().Weekday()
	year, month, day := time.Now().Date()
	day += (week - int(weekDay))
	dayTime := time.Date(year, month, int(day), 0, 0, 0, 0, Server_Location)
	ymd := dayTime.Format(TimeYMD)
	timeStr := ymd + " " + hms
	formatTime, _ := time.ParseInLocation(TimeFormate, timeStr, Server_Location)
	return formatTime.Unix()

}

// 获取今天0点时间
func GetNowDay0Unix(t int64) int64 {
	t1 := time.Unix(t, 0)
	tm1 := time.Date(t1.Year(), t1.Month(), t1.Day(), 0, 0, 0, 0, t1.Location())
	return tm1.Unix()
}


func GetNowDaySpecUnix(t int64, hour, min, sec int) int64 {
	t1 := time.Unix(t, 0)
	tm1 := time.Date(t1.Year(), t1.Month(), t1.Day(), hour, min, sec, 0, t1.Location())
	return tm1.Unix()
}

//计算现在里下次周几几点的时间
func GetNextWeekTime(weekDay time.Weekday, hour, minute, second int) time.Time {
	now := time.Now()
	var next time.Time

	//计算下次执行时间
	next = time.Date(now.Year(), now.Month(), now.Day(), hour, minute, second, 0, now.Location())

	days := (int(weekDay) + 7 - int(now.Weekday())) % 7
	if days != 0 {
		next = next.Add(24 * time.Hour * time.Duration(days))
	} else {
		if next.Unix() <= now.Unix() {
			next = next.Add(7 * 24 * time.Hour)
		}
	}
	return next
}

//计算当前时间到下一个整点时间
func GetNextFullTime() (next time.Time) {
	now := time.Now()
	nowFullTime := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
	nextTime := nowFullTime.Unix() + HOUR
	return time.Unix(nextTime, 0)
}

//以当前时间为节点，计算最近的下一个几号几点的时间戳
func GetNextMonthDay(monthDay, hour, minute, second int) time.Time {
	now := time.Now()
	nowMonthTime := time.Date(now.Year(), now.Month(), monthDay, hour, minute, second, 0, now.Location())
	if now.Unix() < nowMonthTime.Unix() {
		return nowMonthTime
	}
	nextTime := time.Date(now.Year(), now.Month()+1, monthDay, hour, minute, second, 0, now.Location())
	return nextTime
}

//以当前时间为节点，计算最近的上一个几号几点的时间戳
func GetLastMonthDay(monthDay, hour, minute, second int) time.Time {
	now := time.Now()
	nowMonthTime := time.Date(now.Year(), now.Month(), monthDay, hour, minute, second, 0, now.Location())
	if now.Unix() > nowMonthTime.Unix() {
		return nowMonthTime
	}
	lastTime := time.Date(now.Year(), now.Month()-1, monthDay, hour, minute, second, 0, now.Location())
	return lastTime
}

//判断当前是否是周末
func CheckWeekEnd() bool {
	weekDay := time.Now().Weekday()
	if weekDay == time.Sunday || weekDay == time.Saturday {
		return true
	}
	return false
}
