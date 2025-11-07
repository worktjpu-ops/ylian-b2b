package model

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TimeRange 时间组件
type TimeRange struct {
	StartTime *gtime.Time `json:"start_time" dc:"开始日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
	EndTime   *gtime.Time `json:"end_time"   dc:"结束日期" v:"date-format:Y-m-d H:i:s#时间格式错误"`
}

// 分页器 Paginator

// PaginationInput 分页
type PaginationInput struct {
	Page int `json:"page" d:"1"  v:"min:1#分页号码错误" dc:"分页号码"`
	Size int `json:"size" d:"10" v:"max:100#分页数量最大100条" dc:"分页数量"`
}
