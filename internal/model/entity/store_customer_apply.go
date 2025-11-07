// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCustomerApply is the golang structure for table store_customer_apply.
type StoreCustomerApply struct {
	ApplyId      int64       `json:"apply_id"       orm:"apply_id"       ` // 申请编号
	StoreId      uint        `json:"store_id"       orm:"store_id"       ` // 供应商编号
	SellerId     uint        `json:"seller_id"      orm:"seller_id"      ` // 供应商用户
	BuyerStoreId uint        `json:"buyer_store_id" orm:"buyer_store_id" ` // 采购商编号
	BuyerId      uint        `json:"buyer_id"       orm:"buyer_id"       ` // 采购商用户
	ApplyType    string      `json:"apply_type"     orm:"apply_type"     ` // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState   int         `json:"apply_state"    orm:"apply_state"    ` // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
