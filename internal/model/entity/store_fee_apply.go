// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreFeeApply is the golang structure for table store_fee_apply.
type StoreFeeApply struct {
	ApplyId     string      `json:"apply_id"      orm:"apply_id"      ` // 主键
	StoreId     uint        `json:"store_id"      orm:"store_id"      ` // 供应商编码
	AdminId     uint        `json:"admin_id"      orm:"admin_id"      ` // 操作管理员
	ApplyFrom   string      `json:"apply_from"    orm:"apply_from"    ` // 申请来源：颖链客服申请 y2y,供应商申请 s2y
	State       int         `json:"state"         orm:"state"         ` // 状态：10 待审核;20 通过;30 不通过
	Cfg         string      `json:"cfg"           orm:"cfg"           ` // 付费订阅详情： StoreConfigFeeOutput
	IsSoftTrial bool        `json:"is_soft_trial" orm:"is_soft_trial" ` // 是否包含pc软件订阅试用
	SalePrice   float64     `json:"sale_price"    orm:"sale_price"    ` // 售价
	PayAmount   float64     `json:"pay_amount"    orm:"pay_amount"    ` // 实付金额
	ApplyAt     *gtime.Time `json:"apply_at"      orm:"apply_at"      ` // 申请日期
	AuditAt     *gtime.Time `json:"audit_at"      orm:"audit_at"      ` // 审核日期
	PayAt       *gtime.Time `json:"pay_at"        orm:"pay_at"        ` // 支付日期
	CreatedAt   *gtime.Time `json:"created_at"    orm:"created_at"    ` //
	UpdatedAt   *gtime.Time `json:"updated_at"    orm:"updated_at"    ` //
}
