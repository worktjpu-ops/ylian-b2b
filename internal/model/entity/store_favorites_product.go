// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreFavoritesProduct is the golang structure for table store_favorites_product.
type StoreFavoritesProduct struct {
	ProductId int64       `json:"product_id" orm:"product_id" ` // 商品编号
	StoreId   int64       `json:"store_id"   orm:"store_id"   ` // 门店编号
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
