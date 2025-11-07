// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCartTplItem is the golang structure for table store_cart_tpl_item.
type StoreCartTplItem struct {
	TplItemId    int64       `json:"tpl_item_id"    orm:"tpl_item_id"    ` //
	TplId        int64       `json:"tpl_id"        orm:"tpl_id"         `  // 采购模板编号
	BuyerStoreId int64       `json:"buyer_store_id" orm:"buyer_store_id" ` // 卖家店铺编号
	BuyerId      int64       `json:"buyer_id"      orm:"buyer_id"       `  // 卖家用户
	ProductId    int64       `json:"product_id"    orm:"product_id"     `  // 产品编号
	ItemId       int64       `json:"item_id"       orm:"item_id"        `  // 商品编号
	CartQuantity int64       `json:"cart_quantity" orm:"cart_quantity"  `  // 购买商品数量
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"     `  // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"     `  // 跟新时间
}
