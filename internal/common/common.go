package common

import "time"

func DaysDiff(timestamp1, timestamp2 int64) int {
	t1 := time.Unix(timestamp1, 0).Local()
	t2 := time.Unix(timestamp2, 0).Local()

	// 忽略具体时间，只保留日期部分
	date1 := time.Date(t1.Year(), t1.Month(), t1.Day(), 0, 0, 0, 0, time.UTC)
	date2 := time.Date(t2.Year(), t2.Month(), t2.Day(), 0, 0, 0, 0, time.UTC)

	// 计算日期差（天数）
	days := int(date2.Sub(date1).Hours() / 24)

	return days
}

// 计算两个日期相差自然周
func WeeksDiff(timestamp1, timestamp2 int64) int {
	t1 := time.Unix(timestamp1, 0).Local()
	t2 := time.Unix(timestamp2, 0).Local()
	// 计算各自距离最近一个周日的天数（Weekday.Sunday = 0）
	daysToSunday1 := int(t1.Weekday()) // 周日距离自己 0 天，周一距离自己 1 天，依此类推
	daysToSunday2 := int(t2.Weekday())

	// 调整到各自最近的周日
	sunday1 := t1.AddDate(0, 0, -daysToSunday1) // 向前调整到周日
	sunday2 := t2.AddDate(0, 0, -daysToSunday2)

	// 计算两个周日之间的天数差
	daysDiff := int(sunday2.Sub(sunday1).Hours() / 24)

	// 转换为周数（整数除法自动向下取整）
	return daysDiff / 7
}

// 比较两个时间戳相差自然月
func MonthsDiff(timestamp1, timestamp2 int64) int {
	t1 := time.Unix(timestamp1, 0).Local()
	t2 := time.Unix(timestamp2, 0).Local()

	// 提取年和月
	y1, m1 := t1.Year(), int(t1.Month())
	y2, m2 := t2.Year(), int(t2.Month())

	// 计算月份差
	months1 := y1*12 + m1
	months2 := y2*12 + m2
	diff := months2 - months1

	// 如果日期部分不满足“完整月”条件，则减去 1
	if t2.Day() < t1.Day() {
		diff--
	}

	return diff
}

// 获取日期的开始结束
func GetDayTimeRange(dateStr string) (startTimestamp, endTimestamp int64, err error) {
	// 解析日期字符串（默认使用本地时区）
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return 0, 0, err
	}
	// 确保使用本地时区
	localTime := t.Local()
	// 计算当天开始和结束时间
	startOfDay := time.Date(localTime.Year(), localTime.Month(), localTime.Day(), 0, 0, 0, 0, time.Local)
	endOfDay := time.Date(localTime.Year(), localTime.Month(), localTime.Day(), 23, 59, 59, 999999999, time.Local)
	return startOfDay.Unix(), endOfDay.Unix(), nil
}

// 获取周开始日期结束日期
func GetWeekRange(timestamp int64) (startDate, endDate time.Time) {
	// 将时间戳转换为时间对象（使用本地时区）
	t := time.Unix(timestamp, 0).Local()

	// 获取当前是星期几（0=周日，1=周一，..., 6=周六）
	weekday := t.Weekday()

	// 计算距离上一个周日的天数差
	daysToSubtract := int(weekday)

	// 计算所在周的开始日期（周日）
	startDate = time.Date(
		t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location(),
	).AddDate(0, 0, -daysToSubtract)

	// 计算所在周的结束日期（周六 = 周日 + 6天）
	endDate = startDate.AddDate(0, 0, 6)

	// 将结束日期的时间设为 23:59:59.999999999，确保包含整个周六
	endDate = time.Date(
		endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, t.Location(),
	)

	return
}

// 获取月开始日期结束日期
func GetMonthRange(timestamp int64) (startDate, endDate time.Time) {
	// 将时间戳转换为本地时区时间
	t := time.Unix(timestamp, 0).Local()

	year, month := t.Year(), t.Month()

	// 当月开始日期（1日 00:00:00）
	startDate = time.Date(year, month, 1, 0, 0, 0, 0, t.Location())

	// 当月结束日期（下个月1日的前一天 23:59:59.999999999）
	nextMonth := month + 1
	nextYear := year
	if nextMonth > 12 { // 跨年度处理（12月的下个月是1月）
		nextMonth = 1
		nextYear++
	}
	// 下个月1日减去1秒，得到当月最后一天的23:59:59
	endDate = time.Date(nextYear, nextMonth, 1, 0, 0, 0, 0, t.Location()).Add(-time.Second)

	return
}
