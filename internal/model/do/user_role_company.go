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

// UserRoleCompany is the golang structure of table account_user_role_company for DAO operations like Where/Data.
type UserRoleCompany struct {
	g.Meta       `orm:"table:account_user_role_company, do:true"`
	Id           interface{} //
	StoreId      interface{} // 店铺编号
	UserId       interface{} // 用户
	RoleId       interface{} // 角色
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	StoreGroupId interface{} // 集团组织架构
}

type UserRoleCompanyListInput struct {
	ml.BaseList
	Where UserRoleCompany // 查询条件
}

type UserRoleCompanyListOutput struct {
	Items   []*entity.UserRoleCompany // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}
