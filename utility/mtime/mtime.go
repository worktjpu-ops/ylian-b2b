package mtime

import (
	"reflect"
	"time"

	"github.com/gogf/gf/v2/util/gutil"
)
import "github.com/golang-module/carbon/v2"

// NowFunc 当前时间
var NowFunc = func() time.Time {
	return time.Now()
}

// Today 返回今天 0 点到当前时间
func Today() (startTime int64, endTime int64) {
	today := carbon.CreateFromStdTime(NowFunc())

	return today.StartOfDay().TimestampMilli(), today.EndOfDay().TimestampMilli()
}

// Yesterday 昨天时间
func Yesterday() (startTime int64, endTime int64) {
	yesterday := carbon.CreateFromStdTime(NowFunc()).Yesterday()
	return yesterday.StartOfDay().TimestampMilli(), yesterday.EndOfDay().TimestampMilli()
}

// LastNDays 最近N天
func LastNDays(num int) (startTime int64, endTime int64) {
	nowTime := NowFunc()
	startTime = carbon.CreateFromStdTime(nowTime).SubDays(num).TimestampMilli()
	endTime = nowTime.UnixMilli()
	return
}

// LastMonth 最近一个月
func LastMonth() (startTime int64, endTime int64) {
	nowTime := NowFunc()
	startTime = carbon.CreateFromStdTime(nowTime).SubMonthNoOverflow().TimestampMilli()
	endTime = nowTime.UnixMilli()

	return
}

// Month 本月
func Month() (startTime int64, endTime int64) {
	nowTime := NowFunc()
	startTime = carbon.CreateFromStdTime(nowTime).StartOfMonth().TimestampMilli()
	endTime = nowTime.UnixMilli()
	return
}

// Year 本年
func Year() (startTime int64, endTime int64) {
	nowTime := NowFunc()
	startTime = carbon.CreateFromStdTime(nowTime).StartOfYear().TimestampMilli()
	endTime = nowTime.UnixMilli()
	return
}

// GenTimeSeries 生成时间序列, 从start开始，每次增加step，直到end，返回的是每个区间开始点的时间格式
// 如返回 []time.Time{}
func GenTimeSeries(start, end time.Time, step time.Duration) []time.Time {
	var series []time.Time
	for currentTime := start; !currentTime.After(end); currentTime = currentTime.Add(step) {
		series = append(series, currentTime)
	}
	return series
}

// GenStringTimeSeries 生成时间序列, 从start开始，每次增加step，直到end，返回的是区间开始点日期字符串格式
// 如返回 []string{"2022-01-01", "2022-01-02", "2022-01-03"}
func GenStringTimeSeries(start, end time.Time, step StepFunc, layout ...string) []string {
	defLayout := time.DateTime
	if len(layout) > 0 {
		defLayout = layout[0]
	}
	var series []string
	for currentTime := start; end.Sub(currentTime) > 0; currentTime = step(currentTime) {
		series = append(series, currentTime.Format(defLayout))
	}
	return series
}

type StepFunc = func(c time.Time) time.Time

// GetTimeSeriesInterval 根据时间获取横坐标间隔
// see pgsql_func.GetDateTruncInterval
func GetTimeSeriesInterval(start, end time.Time) StepFunc {
	carbonStart := carbon.CreateFromStdTime(start)
	carbonEnd := carbon.CreateFromStdTime(end)
	if carbonEnd.DiffAbsInYears(carbonStart) > 1 {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddYearNoOverflow().StartOfYear().StdTime()
		}
	} else if carbonEnd.DiffAbsInMonths(carbonStart) > 1 {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddMonthNoOverflow().StartOfMonth().StdTime()
		}
	} else if carbonEnd.DiffAbsInDays(carbonStart) > 1 {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddDay().StartOfDay().StdTime()
		}
	} else if carbonEnd.DiffAbsInHours(carbonStart) > 1 {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddHour().StartOfHour().StdTime()
		}
	} else if carbonEnd.DiffAbsInMinutes(carbonStart) > 1 {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddMinute().StartOfMinute().StdTime()
		}
	} else {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddSecond().StartOfSecond().StdTime()
		}
	}
}

func GetTimeSeriesIntervalCustom(timeType string) StepFunc {
	if timeType == "year" {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddYearNoOverflow().StartOfYear().StdTime()
		}
	} else if timeType == "month" {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddMonthNoOverflow().StartOfMonth().StdTime()
		}
	} else {
		return func(t time.Time) time.Time {
			return carbon.CreateFromStdTime(t).AddDay().StartOfDay().StdTime()
		}
	}
}

// FullTimeSequence 给定一个列表，根据 field 字段比较填充
func FullTimeSequence[S ~[]T, T any](slice S, start, end time.Time, key string) S {
	var t T
	tType := reflect.TypeOf(t)
	if tType.Kind() == reflect.Ptr {
		tType = tType.Elem()
	}

	if tType.Kind() != reflect.Struct {
		panic("T must be a struct or a pointer to a struct")
	}

	interval := GetTimeSeriesInterval(start, end)
	series := GenStringTimeSeries(start, end, interval)
	data := make(S, 0, len(series))
	timeMapItem := gutil.SliceToMapWithColumnAsKey(slice, key)

	for _, item := range series {
		if _, ok := timeMapItem[item]; !ok {
			reflectValue := reflect.New(tType)
			if reflectValue.Kind() == reflect.Ptr {
				reflectValue = reflectValue.Elem()
			}

			field := reflectValue.FieldByName(key)
			if field.IsValid() && field.CanSet() && field.Kind() == reflect.String {
				field.SetString(item)
			} else {
				panic("key must be a valid string field in the struct")
			}

			if reflect.TypeOf(t).Kind() == reflect.Ptr {
				data = append(data, reflectValue.Addr().Interface().(T))
			} else {
				data = append(data, reflectValue.Interface().(T))
			}
		} else {
			data = append(data, timeMapItem[item].(T))
		}
	}

	return data
}

// FullTimeSequenceCustom 给定一个列表，根据 field 字段比较填充
func FullTimeSequenceCustom[S ~[]T, T any](slice S, start, end time.Time, key string, timeType string) S {
	var t T
	tType := reflect.TypeOf(t)
	if tType.Kind() == reflect.Ptr {
		tType = tType.Elem()
	}

	if tType.Kind() != reflect.Struct {
		panic("T must be a struct or a pointer to a struct")
	}

	interval := GetTimeSeriesIntervalCustom(timeType)
	series := GenStringTimeSeries(start, end, interval)
	data := make(S, 0, len(series))
	timeMapItem := gutil.SliceToMapWithColumnAsKey(slice, key)

	for _, item := range series {
		if _, ok := timeMapItem[item]; !ok {
			reflectValue := reflect.New(tType)
			if reflectValue.Kind() == reflect.Ptr {
				reflectValue = reflectValue.Elem()
			}

			field := reflectValue.FieldByName(key)
			if field.IsValid() && field.CanSet() && field.Kind() == reflect.String {
				field.SetString(item)
			} else {
				panic("key must be a valid string field in the struct")
			}

			if reflect.TypeOf(t).Kind() == reflect.Ptr {
				data = append(data, reflectValue.Addr().Interface().(T))
			} else {
				data = append(data, reflectValue.Interface().(T))
			}
		} else {
			data = append(data, timeMapItem[item].(T))
		}
	}

	return data
}
