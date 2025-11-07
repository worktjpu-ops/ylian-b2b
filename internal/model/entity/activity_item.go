// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ActivityItem is the golang structure for table activity_item.
type ActivityItem struct {
	ActItemId    int64       `json:"act_item_id"    orm:"act_item_id"    ` // 商品表编号
	StoreId      int64       `json:"store_id"       orm:"store_id"       ` // 发放人店铺编号
	UserId       int64       `json:"user_id"        orm:"user_id"        ` // 发放人
	ProductId    int64       `json:"product_id"     orm:"product_id"     ` // 产品编号
	ItemId       int64       `json:"item_id"        orm:"item_id"        ` // 商品编号
	ActId        int64       `json:"act_id"         orm:"act_id"         ` // 权益卡编号
	ActTypeId    int         `json:"act_type_id"    orm:"act_type_id"    ` // 活动类型编号
	ActTypeKey   string      `json:"act_type_key"   orm:"act_type_key"   ` // 权益子类型：SetPrice 指定价格；Discount 打折；Reduce 减价
	ActTypeValue float64     `json:"act_type_value" orm:"act_type_value" ` // 权益子类型值
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
