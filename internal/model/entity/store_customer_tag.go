// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCustomerTag is the golang structure for table store_customer_tag.
type StoreCustomerTag struct {
	StoreId      uint        `json:"store_id"        orm:"store_id"        ` // 供应商编号
	BuyerStoreId uint        `json:"buyer_store_id"  orm:"buyer_store_id"  ` // 采购商编号
	TagId        int64       `json:"tag_id"          orm:"tag_id"          ` // 分组编号
	CreatedAt    *gtime.Time `json:"created_at"      orm:"created_at"      ` //
	UpdatedAt    *gtime.Time `json:"updated_at"      orm:"updated_at"      ` //
}
