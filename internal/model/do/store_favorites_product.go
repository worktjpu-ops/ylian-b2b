// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreFavoritesProduct is the golang structure of table shop_store_favorites_product for DAO operations like Where/Data.
type StoreFavoritesProduct struct {
	g.Meta    `orm:"table:shop_store_favorites_product, do:true"`
	ProductId interface{} // 商品编号
	StoreId   interface{} // 门店编号
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
