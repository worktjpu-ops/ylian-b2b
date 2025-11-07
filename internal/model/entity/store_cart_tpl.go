// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCartTpl is the golang structure for table store_cart_tpl.
type StoreCartTpl struct {
	TplId        int64       `json:"tpl_id"        orm:"tpl_id"         `  // 采购模板编号
	TplName      string      `json:"tpl_name"      orm:"tpl_name"       `  // 采购模板名称
	BuyerStoreId int64       `json:"buyer_store_id" orm:"buyer_store_id" ` // 卖家店铺编号
	BuyerId      int64       `json:"buyer_id"      orm:"buyer_id"       `  // 卖家用户
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"     `  // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"     `  // 跟新时间
}
