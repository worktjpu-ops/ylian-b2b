// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreAdminTag is the golang structure of table shop_store_admin_tag for DAO operations like Where/Data.
type StoreAdminTag struct {
	g.Meta    `orm:"table:shop_store_admin_tag, do:true"`
	TagId     interface{} // 标签序号
	TagName   interface{} // 标签名称
	TagState  interface{} // 标签状态(BOOL)： true-启用中 false-已禁用
	StoreType interface{} // 标签类型(ENUM)： 1-采购商店铺; 2-供应商店铺
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
