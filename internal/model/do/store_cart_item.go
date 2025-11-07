// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCartItem is the golang structure of table trade_store_cart_item for DAO operations like Where/Data.
type StoreCartItem struct {
	g.Meta       `orm:"table:trade_store_cart_item, do:true"`
	StoreId      interface{} // 店铺编号
	ProductId    interface{} // 产品编号
	ItemId       interface{} // 商品编号
	UserId       interface{} // 用户ID
	CartQuantity interface{} // 购买商品数量
	UnitId       interface{} // 单位编号
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 跟新时间
}
