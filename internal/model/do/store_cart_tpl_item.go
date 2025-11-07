// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCartTplItem is the golang structure of table shop_store_cart_tpl_item for DAO operations like Where/Data.
type StoreCartTplItem struct {
	g.Meta       `orm:"table:shop_store_cart_tpl_item, do:true"`
	TplItemId    interface{} //
	TplId        interface{} // 采购模板编号
	BuyerStoreId interface{} // 卖家店铺编号
	BuyerId      interface{} // 卖家用户
	ProductId    interface{} // 产品编号
	ItemId       interface{} // 商品编号
	CartQuantity interface{} // 购买商品数量
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 跟新时间
}
