// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreProtocolRecord is the golang structure for table store_protocol_record.
type StoreProtocolRecord struct {
	Id           int64       `json:"id"             orm:"id"             ` // 协议价记录编号
	StoreId      uint        `json:"store_id"       orm:"store_id"       ` // 供应商编号
	BuyerStoreId uint        `json:"buyer_store_id" orm:"buyer_store_id" ` // 采购商编号
	SellerId     uint64      `json:"seller_id"      orm:"seller_id"      ` // 供应商用户
	Content      string      `json:"content"        orm:"content"        ` // 记录
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
