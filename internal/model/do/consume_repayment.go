// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ConsumeRepayment is the golang structure of table pay_consume_repayment for DAO operations like Where/Data.
type ConsumeRepayment struct {
	g.Meta    `orm:"table:pay_consume_repayment, do:true"`
	CtrId     interface{} // 还款编号
	OrderIds  interface{} // 订单编号(DOT),最多支32 个
	ExtParam  interface{} // 预留字段，扩展参数
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
