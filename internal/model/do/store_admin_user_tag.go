// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreAdminUserTag is the golang structure of table shop_store_admin_user_tag for DAO operations like Where/Data.
type StoreAdminUserTag struct {
	g.Meta    `orm:"table:shop_store_admin_user_tag, do:true"`
	StoreId   interface{} // 供应商/采购商的ID
	TagId     interface{} // 标签序号
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
