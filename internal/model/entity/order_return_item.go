package entity

import "github.com/gogf/gf/v2/os/gtime"

// OrderReturnItem is the golang structure for table order_return_item.
type OrderReturnItem struct {
	OrderReturnItemId      uint        `json:"order_return_item_id"      `                                 // 编号
	OrderId                string      `json:"order_id"                  `                                 // 订单编号
	ReturnId               string      `json:"return_id"                 `                                 // 退单号
	OrderItemId            uint64      `json:"order_item_id"             `                                 // 订单项目编号
	ItemId                 uint64      `json:"item_id"                   orm:"item_id"                   ` // 商品SKU编号
	ProductId              int64       `json:"product_id"                orm:"product_id"                ` // 产品编号
	StoreId                uint        `json:"store_id"                  orm:"store_id"                  ` // 店铺编号
	BuyerUserId            int64       `json:"buyer_user_id"             orm:"buyer_user_id"             ` // 买家编号
	BuyerStoreId           uint        `json:"buyer_store_id"            orm:"buyer_store_id"            ` // 买家是否有店铺
	ReturnItemNum          float64     `json:"return_item_num"           orm:"return_item_num"           ` // 退货商品数量
	ReturnStateId          int         `json:"return_state_id"           orm:"return_state_id"           ` // 卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消
	ReturnReasonId         int         `json:"return_reason_id"          orm:"return_reason_id"          ` // 退款理由
	ReturnItemNote         string      `json:"return_item_note"          orm:"return_item_note"          ` // 退货申请原因
	ReturnItemStoreRemark  string      `json:"return_item_store_remark"  orm:"return_item_store_remark"  ` // 商家备注
	ReturnItemSubtotal     float64     `json:"return_item_subtotal"      orm:"return_item_subtotal"      ` // 退款总额
	ReturnItemCommisionFee float64     `json:"return_item_commision_fee" orm:"return_item_commision_fee" ` // 退款佣金总额
	ReturnItemImage        string      `json:"return_item_image"         orm:"return_item_image"         ` // 退款凭据(DOT)
	CreatedAt              *gtime.Time `json:"created_at"                orm:"created_at"                ` //
	UpdatedAt              *gtime.Time `json:"updated_at"                orm:"updated_at"                ` //
}
