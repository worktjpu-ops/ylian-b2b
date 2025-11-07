// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreFee is the golang structure for table store_fee.
type StoreFee struct {
	Id        int64       `json:"id"         orm:"id"         ` // 主键
	StoreId   uint        `json:"store_id"   orm:"store_id"   ` // 供应商编码
	SrvId     string      `json:"srv_id"     orm:"srv_id"     ` // 服务ID: 付费服务：平台使用费 PlatformFee；平台基础服务费 BaseSrvFee；诚信经营保证金 DepositFee
	State     int         `json:"state"      orm:"state"      ` // 状态：10 可用;20 作废
	Detail    string      `json:"detail"     orm:"detail"     ` // 配置详情
	IsTrial   bool        `json:"is_trial"   orm:"is_trial"   ` // 是否试用
	StartAt   int64       `json:"start_at"   orm:"start_at"   ` // 生效日期
	EndAt     int64       `json:"end_at"     orm:"end_at"     ` // 截止日期
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
