package time_util

import (
	"fmt"
	"strconv"
	"time"
)

type DATE_FORMAT string

const (
	TenMinutes                        = 10 * 60 * 1000
	DATE_FORMAT1          DATE_FORMAT = "2006-01-02 15:04:05"
	DATE_FORMAT_DEFAULT   DATE_FORMAT = "2006-01-02 15:04:05"
	DATE_FORMAT_MONTH_DAY DATE_FORMAT = "01-02" // 月日
)

func DayBegin() time.Time {
	end := time.Now()
	_, offset := end.Zone()
	s := end.Unix()
	s = s - (s+int64(offset))%(24*60*60)
	return time.Unix(s, 0)
}

// NowMs 当前时间戳（毫秒）
func NowMs() int64 {
	return time.Now().UnixNano() / 1e6
}

func DateNow() int64 {
	return time.Now().Unix() * 1000
}

// NowS 当前时间戳（秒）
func NowS() int64 {
	return time.Now().Unix()
}

// 弃用，因为没有支持使用format
func FormatDate(timestamp int64, format DATE_FORMAT) string {
	if len(format) == 0 {
		format = DATE_FORMAT_DEFAULT
	}
	t := time.Unix(timestamp/1000, timestamp%1000)

	return t.Format(string(format))
}

// 把 当前时间戳（毫秒）转为指定格式
func FormatDateTime(t time.Time, format DATE_FORMAT) string {
	if len(format) == 0 {
		format = DATE_FORMAT_DEFAULT
	}
	return t.Format(string(format))
}

// 将毫秒转化成时分秒的形式
func FormatDuration(milliseconds int64) string {
	duration := time.Duration(milliseconds) * time.Millisecond
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

// 将2023.8.1转成毫秒时间戳
func ParseDate(date string) int64 {
	t, _ := time.ParseInLocation("2006.1.2", date, time.Local)
	return t.UnixNano() / 1e6
}

// 获取今天零点毫秒时间戳
func TruncToTimestamp(t time.Time) int64 {
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	return t.UnixMilli()
}

// 截取24小时时间戳针对时间戳
func TruncToDate(timestamp int64) int64 {
	t := time.UnixMilli(timestamp)
	return TruncToTimestamp(t)
}

// 获取截取的24小时的当前时间对象
func GetTruncToday() int64 {
	t := time.Now()
	return TruncToTimestamp(t)
}

// 获取昨天最后一秒
func GetYesterdayEndtime() int64 {
	t := time.Now()
	return TruncToTimestamp(t) - 1000
}

func ParseTimeStr(dateTimeStr string, locationStr string) (time.Time, error) {
	location, _ := time.LoadLocation(locationStr)
	t, e := time.ParseInLocation("2006-01-02 15:04:05", dateTimeStr, location)
	return t, e
}

func AfterXMinutes(x int64) int64 {
	return NowMs() + x*60*1000
}

func BeforeXMinutes(x int64) int64 {
	return NowMs() - x*60*1000
}

// 获取今天的UTC日期
func GetTodayUTCString() string {
	return time.Now().Local().Format("20060102")
}

// 判断当前时间是否大于8.1日
func IsAfterUpgradeSchoolYearDate(date string) bool {
	month, _ := strconv.Atoi(date[:1])
	day, _ := strconv.Atoi(date[2:])
	now := time.Now()
	return now.After(time.Date(now.Year(), time.Month(month), day, 0, 0, 0, 0, time.Local))
}

func NowYear() int {
	return time.Now().Year()
}

func GetSchoolYearEndDate(schoolYear int) int64 {
	res := time.Date(schoolYear+1, 8, 31, 23, 59, 59, 0, time.Local)
	return res.UnixMilli()
}

// GetSchoolYearTime 获取学年的开始时间和结束时间
func GetSchoolYearTime(year int) (time.Time, time.Time) {
	locationStr := "Asia/Shanghai"
	beginTimeStr := fmt.Sprintf("%d-09-01 00:00:00", year)
	endTimeStr := fmt.Sprintf("%d-08-31 23:59:59", year+1)
	bt, _ := ParseTimeStr(beginTimeStr, locationStr)
	et, _ := ParseTimeStr(endTimeStr, locationStr)
	return bt, et
}

func BeforeTenMinutes() int64 {
	return DateNow() - TenMinutes
}

func FormatTime(timestamp int64, format string) string {
	return time.Unix(timestamp/1000, 0).Format(format)
}

// 重复获取星期时间戳
func GetLoopWeekdayTimestamps(todayTimeStamp int64, endTimeStamp *int64, notSelf bool) []int64 {
	var (
		mondays []int64
		weeks   int
		start   = 0
	)
	// 将今天的时间戳转换为时间对象(转换成只有日期没)
	today := time.UnixMilli(todayTimeStamp)
	if endTimeStamp != nil {
		if notSelf {
			start = 1
		}
		// 将结束日期的时间戳转换为时间对象
		endDate := time.UnixMilli(*endTimeStamp)
		weeks = int(endDate.Sub(today).Hours()/24/7 + 1)
		// 从今天所在的周开始遍历
		for ; start < weeks; start++ {
			current := today.AddDate(0, 0, start*7)
			if current.Weekday() == today.Weekday() {
				mondays = append(mondays, TruncToTimestamp(current))
			}
		}
	} else {
		mondays = append(mondays, TruncToTimestamp(today))
	}
	return mondays
}

// 获取一周日期
func GetWeekDays() []int64 {
	var timestamps []int64
	now := time.Now()

	// 获取当前是星期几
	weekday := now.Weekday()
	if weekday == 0 {
		weekday = 7 // 如果今天周日,将weekday设为7
	}
	// 计算本周的开始日期(周一)
	monday := now.AddDate(0, 0, -int(weekday)+1)
	// 循环获取本周每一天的时间戳
	for i := 0; i < 7; i++ {
		day := monday.AddDate(0, 0, i)
		timestamps = append(timestamps, TruncToTimestamp(day))
	}
	return timestamps
}

// ConvertToHourMin
//
//	@Description:
//
// 转换相对时间戳为hh:mm
//
//	@param relativeTime 相对时间戳，相对凌晨0点的值,单位毫秒
//	@return string
func ConvertToHourMin(relativeTime int64) string {
	relativeTime = relativeTime / 1000
	hour := relativeTime / 3600
	min := (relativeTime % 3600) / 60
	return fmt.Sprintf("%02d:%02d", hour, min)
}
