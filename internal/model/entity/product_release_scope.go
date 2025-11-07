// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductReleaseScope is the golang structure for table product_release_scope.
type ProductReleaseScope struct {
	ItemScopeId int64       `json:"item_scope_id" orm:"item_scope_id" ` // 商品sku发布范围编号
	StoreId     uint        `json:"store_id"    orm:"store_id"    `     // 供应商编号
	ItemId      uint64      `json:"item_id"     orm:"item_id"     `     // 商品SKU编号
	ProductId   uint64      `json:"product_id"  orm:"product_id"  `     // 商品S编号
	ScopeOpt    string      `json:"scope_opt"   orm:"scope_opt"   `     // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	ScopeObj    string      `json:"scope_obj"   orm:"scope_obj"   `     // 可见范围对象：tag 标签；store 店铺
	ScopeVal    int64       `json:"scope_val"   orm:"scope_val"   `     // 可见范围对象值
	CreatedAt   *gtime.Time `json:"created_at"  orm:"created_at"  `     //
	UpdatedAt   *gtime.Time `json:"updated_at"  orm:"updated_at"  `     //
}
