package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 创建角色
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyRoleAddReq struct {
	g.Meta `path:"/account/role/add" tags:"角色" method:"post" summary:"创建角色"  auth:"res:SellerRole:c"`

	RoleName   string   `json:"role_name"    v:"required#请输入角色名称"`
	Permission []string `json:"employee_no"  v:"required#请输入权限"`
}

type SellerMyRoleAddRes struct {
	RoleId int64 `json:"role_id,omitempty"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyRoleEditReq struct {
	g.Meta `path:"/account/role/edit" tags:"角色" method:"post" summary:"创建角色"  auth:"res:SellerRole:u"`

	RoleId     int64    `json:"role_id"      v:"required#请输入角色编号"`
	RoleName   string   `json:"role_name"    v:"required#请输入角色名称"`
	Permission []string `json:"employee_no"  v:"required#请输入权限"`
}

type SellerMyRoleEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyRoleListReq struct {
	g.Meta `path:"/account/role/list" tags:"角色" method:"get" summary:"创建角色"  auth:"res:SellerRole:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"asc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"role_sort"   v:"required|in:role_sort"             dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search"` // 搜索
}

type SellerMyRoleListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyRoleReq struct {
	g.Meta `path:"/account/role" tags:"角色" method:"get" summary:"创建角色"  auth:"res:SellerRole:r"`

	RoleId int64 `json:"role_id"      v:"required#请输入角色编号"`
}

type SellerMyRoleRes entity.StoreRole
