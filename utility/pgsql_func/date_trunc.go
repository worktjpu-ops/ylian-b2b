package pgsql_func

import (
	"fmt"
	"time"

	"github.com/golang-module/carbon/v2"
)

// GetDateTruncInterval 根据时间获取间隔
// see mtime.GetTimeSeriesInterval
func GetDateTruncInterval(start, end time.Time) string {
	const (
		year   = "year"
		month  = "month"
		day    = "day"
		hour   = "hour"
		minute = "minute"
		second = "second"
	)

	carbonStart := carbon.CreateFromStdTime(start)
	carbonEnd := carbon.CreateFromStdTime(end)
	if carbonEnd.DiffAbsInYears(carbonStart) > 1 {
		return year
	} else if carbonEnd.DiffAbsInMonths(carbonStart) > 1 {
		return month
	} else if carbonEnd.DiffAbsInDays(carbonStart) > 1 {
		return day
	} else if carbonEnd.DiffAbsInHours(carbonStart) > 1 {
		return hour
	} else if carbonEnd.DiffAbsInMinutes(carbonStart) > 1 {
		return minute
	} else {
		return second
	}
}

// DateTrunc 生成 date_trunc 函数
func DateTrunc(field, alias string, start, end time.Time) string {
	return fmt.Sprintf("date_trunc('%s', %s) AS %s", GetDateTruncInterval(start, end), field, alias)
}
