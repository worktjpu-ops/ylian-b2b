// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreMemberPrice is the golang structure for table store_member_price.
type StoreMemberPrice struct {
	Id          int64       `json:"id"           orm:"id"           ` // 会员价编号
	StoreId     uint        `json:"store_id"     orm:"store_id"     ` // 供应商编号
	TagId       int64       `json:"tag_id"       orm:"tag_id"       ` // 客户标签编号
	ItemId      uint64      `json:"item_id"      orm:"item_id"      ` // 商品SKU编号
	ProductId   int64       `json:"product_id"   orm:"product_id"   ` // 商品S编号
	UnitId      int64       `json:"unit_id"      orm:"unit_id"      ` // 单位编码
	MemberPrice float64     `json:"member_price" orm:"member_price" ` // 协议价
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` //
}
