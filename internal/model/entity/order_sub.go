// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderSub is the golang structure for table order_sub.
type OrderSub struct {
	OrderSubId   string      `json:"orderSubId"   orm:"order_sub_id"   ` // 子订单编号
	OrderId      string      `json:"orderId"      orm:"order_id"       ` // 订单编号
	BuyerId      int64       `json:"buyerId"      orm:"buyer_id"       ` // 买家编号
	BuyerStoreId int64       `json:"buyerStoreId" orm:"buyer_store_id" ` // 买家店铺编号
	StoreId      int64       `json:"storeId"      orm:"store_id"       ` // 卖家店铺编号
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"     ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"     ` // 更新时间
}
