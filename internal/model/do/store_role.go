// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreRole is the golang structure of table shop_store_role for DAO operations like Where/Data.
type StoreRole struct {
	g.Meta    `orm:"table:shop_store_role, do:true"`
	RoleId    interface{} // 角色
	RoleName  interface{} // 用户
	RoleKey   interface{} // 用户key
	StoreId   interface{} // 店铺编号
	Resource  interface{} // 角色资源
	Buildin   interface{} // 是否内置
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	RoleSort  interface{} // 排序字段
}

type StoreRoleListInput struct {
	ml.BaseList
	Where StoreRole // 查询条件
}

type StoreRoleListOutput struct {
	Items   []*entity.StoreRole // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}
