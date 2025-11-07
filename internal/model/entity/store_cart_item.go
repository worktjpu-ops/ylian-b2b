// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCartItem is the golang structure for table store_cart_item.
type StoreCartItem struct {
	StoreId      int64       `json:"store_id"      orm:"store_id"      ` // 店铺编号
	ProductId    int64       `json:"product_id"    orm:"product_id"    ` // 产品编号
	ItemId       int64       `json:"item_id"       orm:"item_id"       ` // 商品编号
	UserId       int64       `json:"user_id"       orm:"user_id"       ` // 用户编号
	CartQuantity float64     `json:"cart_quantity" orm:"cart_quantity" ` // 购买商品数量
	UnitId       int64       `json:"unit_id"       orm:"unit_id" `       // 单位编码
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"    ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"    ` // 跟新时间

	StoreName    string `json:"store_name"      orm:"-"          `   // 店铺名称
	StoreGradeId uint   `json:"store_grade_id"  orm:"-"            ` // 店铺等级
	StoreLogo    string `json:"store_logo"      orm:"-"            ` // 店铺logo

	Unit *ProductItemUnit `json:"unit" orm:"-"`
}
