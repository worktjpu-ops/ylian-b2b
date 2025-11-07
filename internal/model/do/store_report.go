// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreReport is the golang structure of table shop_store_report for DAO operations like Where/Data.
type StoreReport struct {
	g.Meta          `orm:"table:shop_store_report, do:true"`
	ReportId        interface{} // 自定义报表编号
	ReportName      interface{} // 自定报表名字
	ReportKey       interface{} // 自定义报表key，决定了报表类型和调用函数
	StoreId         interface{} // 店铺编号
	QueryConditions interface{} // 自定义查询条件
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
}
