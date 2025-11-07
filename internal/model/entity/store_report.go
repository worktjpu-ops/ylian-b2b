// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreReport is the golang structure for table store_report.
type StoreReport struct {
	ReportId        int64       `json:"report_id"        orm:"report_id"        ` // 自定义报表编号
	ReportName      string      `json:"report_name"      orm:"report_name"      ` // 自定报表名字
	ReportKey       string      `json:"report_key"       orm:"report_key"       ` // 自定义报表key，决定了报表类型和调用函数
	StoreId         int64       `json:"store_id"         orm:"store_id"         ` // 店铺编号
	QueryConditions string      `json:"query_conditions" orm:"query_conditions" ` // 自定义查询条件
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
}
