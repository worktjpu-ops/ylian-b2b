// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreFavorites is the golang structure of table shop_store_favorites for DAO operations like Where/Data.
type StoreFavorites struct {
	g.Meta     `orm:"table:shop_store_favorites, do:true"`
	FStoreId   interface{} // 收藏的店铺编号
	FStoreType interface{} // 店铺类型(ENUM): 1-采购商; 2-供应商店铺
	StoreId    interface{} // 店铺编号
	StoreType  interface{} // 店铺类型(ENUM): 1-采购商; 2-供应商店铺
	UserId     interface{} // 用户编号
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 跟新时间
}
