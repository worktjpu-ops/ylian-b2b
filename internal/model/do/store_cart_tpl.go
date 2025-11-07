// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCartTpl is the golang structure of table shop_store_cart_tpl for DAO operations like Where/Data.
type StoreCartTpl struct {
	g.Meta       `orm:"table:shop_store_cart_tpl, do:true"`
	TplId        interface{} // 采购模板编号
	TplName      interface{} // 采购模板名称
	BuyerStoreId interface{} // 卖家店铺编号
	BuyerId      interface{} // 卖家用户
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 跟新时间
}
