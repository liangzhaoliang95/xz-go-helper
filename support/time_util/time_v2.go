/**
 * @author  zhaoliang.liang
 * @date  2026/6/23 11:38
 */

package time_util

import (
	"fmt"
	"strconv"
	"time"
)

const (
	TIME_SCALE_DAY   = 1
	TIME_SCALE_WEEK  = 2
	TIME_SCALE_MONTH = 3
	TIME_SCALE_YEAR  = 4
)

// 获取开始结束时间戳
func GetBeforehandTimestamp(timeScale int) (int64, int64) {
	start, end := GetBeforehandTime(timeScale)
	return start.UnixMilli(), end.UnixMilli()
}

func GetBeforehandTime(timeScale int) (start, end time.Time) {
	// 获取当前时间
	now := TruncToTimeObj(time.Now())
	end = now.AddDate(0, 0, -1)
	start = end
	switch timeScale {
	case TIME_SCALE_DAY:
		return
	case TIME_SCALE_WEEK:
		start = end.AddDate(0, 0, -7)
		return
	case TIME_SCALE_MONTH:
		start = end.AddDate(0, -1, 0)
		return
	case TIME_SCALE_YEAR:
		start = end.AddDate(-1, 0, 0)
	default:
		break
	}
	return
}

// 获取前天开始,之前一天,一周,一月,一年的时间戳
func GetBeforehandTimestamps(timeScale int) []int64 {
	var (
		res        = []int64{}
		start, end time.Time
	)
	// 获取当前时间
	now := TruncToTimeObj(time.Now())

	start = now.AddDate(0, 0, -1)
	switch timeScale {
	case TIME_SCALE_DAY:
		res = append(res, start.UnixMilli())
		return res
	case TIME_SCALE_WEEK:
		end = start.AddDate(0, 0, -7)
	case TIME_SCALE_MONTH:
		end = start.AddDate(0, -1, 0)
	case TIME_SCALE_YEAR:
		end = start.AddDate(-1, 0, 0)
	default:
		break
	}
	for end.Before(start) {
		res = append(res, start.UnixMilli())
		start = start.AddDate(0, 0, -1)

	}
	return res
}

// 截取24小时时间戳针对时间对象
func TruncToTimeObj(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// 毫秒时间转 00:00:00 格式 要规避时区问题 不要+8
func MilliToTimeStr(milli int64) string {
	t := time.Unix(0, milli*int64(time.Millisecond)).UTC()
	return t.Format("15:04:05")
}

// 开始时间 结束时间 转为 2022-05-01 周六 10:00 ~ 11:00 格式(用中文)
func TimeToTimeStr(bTime, eTime int64) string {
	// 输入的开始时间和结束时间（以毫秒为单位的时间戳）
	startTimestamp := int64(bTime) // 2022-05-01 10:00:00
	endTimestamp := int64(eTime)   // 2022-05-01 11:00:00

	// 将时间戳转换为 time.Time 类型
	startTime := time.Unix(0, startTimestamp*int64(time.Millisecond))
	endTime := time.Unix(0, endTimestamp*int64(time.Millisecond))

	// 获取星期几
	weekDay := startTime.Weekday()
	weekDayStr := ""
	switch weekDay {
	case time.Monday:
		weekDayStr = "周一"
	case time.Tuesday:
		weekDayStr = "周二"
	case time.Wednesday:
		weekDayStr = "周三"
	case time.Thursday:
		weekDayStr = "周四"
	case time.Friday:
		weekDayStr = "周五"
	case time.Saturday:
		weekDayStr = "周六"
	case time.Sunday:
		weekDayStr = "周日"
	default:
		break
	}

	// 格式化输出
	output := fmt.Sprintf(
		"%s %s %s ~ %s",
		startTime.Format("2006-01-02"),
		weekDayStr,
		startTime.Format("15:04"),
		endTime.Format("15:04"),
	)
	fmt.Println(output)
	return output
}

func GetTodayUnixMilli(endTime int64) int64 {
	end := TruncToTimeObj(time.UnixMilli(endTime)).UnixMilli()
	preEnd := TruncToTimeObj(time.Now()).UnixMilli()
	if end >= preEnd {
		return preEnd
	}
	return endTime
}

// GetTimeStr 获取时间字符串
func GetTimeStr(t int64) string {
	if t == 0 {
		return "-"
	}
	return time.Unix(0, t*int64(time.Millisecond)).Format("2006-01-02 15:04:05")
}

// 时间戳转 yyyy-MM-dd HH:mm:ss
func TimestampToTimeStr(timestamp int64) string {
	return time.Unix(timestamp/1000, 0).Format("2006-01-02 15:04:05")
}

// 获取指定天的零点的时间戳
func GetZeroTimeByDay(dayStr string) (int64, int64) {
	// 获取当前时间
	now := time.Now()
	timeDate, _ := time.ParseInLocation("20060102", dayStr, now.Location())
	year, month, day := timeDate.Date()
	zeroTime := time.Date(year, month, day, 0, 0, 0, 0, now.Location())
	zeroTimestamp := zeroTime.Unix() * 1000

	endTime := time.Date(year, month, day, 24, 0, 0, 0, now.Location())
	endTimestamp := endTime.Unix() * 1000

	return zeroTimestamp, endTimestamp
}

// 获取昨天的UTC日期
func GetYesterdayUTCString() string {
	return time.Now().AddDate(0, 0, -1).Local().Format("20060102")
}

// 获取本月的年月UTC日期
func GetMonthUTCString() string {
	return time.Now().Local().Format("200601")
}

// 获取本月每天的UTC日期
func GetMonthlyDaysUTCString() []string {
	var days []string
	now := time.Now()
	year, month, _ := now.Date()
	thisMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, now.Location())
	thisMonthStr := now.Local().Format("200601")
	for day := 1; day <= thisMonth.Day(); day++ {
		var dayUTC string
		if day < 10 {
			dayUTC = thisMonthStr + "0" + strconv.Itoa(day)
		} else {
			dayUTC = thisMonthStr + strconv.Itoa(day)
		}
		days = append(days, dayUTC)
	}
	return days
}

// 获取指定日期当月每天的UTC日期
func GetMonthlyDaysUTCStringByDate(dayStr string) []string {
	var days []string
	now := time.Now()
	timeDate, _ := time.ParseInLocation("20060102", dayStr, now.Location())
	year, month, _ := timeDate.Date()
	thisMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, now.Location())
	thisMonthStr := time.Now().Local().Format("200601")
	for day := 1; day <= thisMonth.Day(); day++ {
		var dayUTC string
		if day < 10 {
			dayUTC = thisMonthStr + "0" + strconv.Itoa(day)
		} else {
			dayUTC = thisMonthStr + strconv.Itoa(day)
		}
		days = append(days, dayUTC)
	}
	return days
}

// 获取今天零点的时间戳
func GetTodayZeroTime() (int64, int64) {
	// 获取当前时间
	now := time.Now()
	year, month, day := now.Date()
	zeroTime := time.Date(year, month, day, 0, 0, 0, 0, now.Location())
	zeroTimestamp := zeroTime.Unix() * 1000

	endTime := time.Date(year, month, day, 24, 0, 0, 0, now.Location())
	endTimestamp := endTime.Unix() * 1000

	return zeroTimestamp, endTimestamp
}

// 获取昨天零点的时间戳
func GetYesterdayZeroTime() (int64, int64) {
	todayZero, _ := GetTodayZeroTime()
	return todayZero - 24*60*60*1000, todayZero
}
