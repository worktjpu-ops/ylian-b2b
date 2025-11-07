// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ConsumeRepayment is the golang structure for table consume_repayment.
type ConsumeRepayment struct {
	CtrId     string      `json:"ctr_id"     orm:"ctr_id"     ` // 还款编号
	OrderIds  string      `json:"order_ids"  orm:"order_ids"  ` // 订单编号(DOT),最多支32 个
	ExtParam  string      `json:"ext_param"  orm:"ext_param"  ` // 预留字段，扩展参数
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
}
