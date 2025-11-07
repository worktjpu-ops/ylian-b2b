// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreProtocolPrice is the golang structure for table store_protocol_price.
type StoreProtocolPrice struct {
	Id            int64       `json:"id"             orm:"id"             ` // 协议编号
	StoreId       uint        `json:"store_id"       orm:"store_id"       ` // 供应商编号
	BuyerStoreId  uint        `json:"buyer_store_id" orm:"buyer_store_id" ` // 采购商编号
	ItemId        uint64      `json:"item_id"        orm:"item_id"        ` // 商品SKU编号
	ProductId     uint64      `json:"product_id"     orm:"product_id"     ` // 商品S编号
	UnitId        int64       `json:"unit_id"        orm:"unit_id"        ` // 单位标识
	ProtocolPrice float64     `json:"protocol_price" orm:"protocol_price" ` // 协议价
	CreatedAt     *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt     *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
