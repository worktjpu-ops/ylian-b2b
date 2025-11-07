// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderItemReceive is the golang structure for table order_item_receive.
type OrderItemReceive struct {
	ReceiveItemId     int64       `json:"receive_item_id"     orm:"receive_item_id"     ` // 收货编号
	OrderId           string      `json:"order_id"            orm:"order_id"            ` // 订单编号
	OrderItemId       int64       `json:"order_item_id"       orm:"order_item_id"       ` // 订单编号
	BuyerId           int64       `json:"buyer_id"            orm:"buyer_id"            ` // 收货人编号
	BuyerStoreId      int64       `json:"buyer_store_id"      orm:"buyer_store_id"      ` // 买家店铺编号
	StoreId           int64       `json:"store_id"            orm:"store_id"            ` // 卖家店铺编号
	ProductId         int64       `json:"product_id"          orm:"product_id"          ` // 产品编号
	ProductName       string      `json:"product_name"        orm:"product_name"        ` // 商品名称
	ItemId            int64       `json:"item_id"             orm:"item_id"             ` // 货品编号
	ItemName          string      `json:"item_name"           orm:"item_name"           ` // 商品名称
	OrderItemQuantity float64     `json:"order_item_quantity" orm:"order_item_quantity" ` // 商品数量
	ReceiveQuantity   float64     `json:"receive_quantity"    orm:"receive_quantity"    ` // 商品收货数量
	CreatedAt         *gtime.Time `json:"created_at"          orm:"created_at"          ` //
	UpdatedAt         *gtime.Time `json:"updated_at"          orm:"updated_at"          ` //
}
