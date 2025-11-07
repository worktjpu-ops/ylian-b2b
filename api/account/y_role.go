package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 创建角色
// ---------------------------------------------------------------------------------------------------------------------

type YlMyRoleAddReq struct {
	g.Meta `path:"/account/role/add" tags:"角色" method:"post" summary:"创建角色"  auth:"res:YlMy:c"`

	RoleName   string   `json:"role_name"    v:"required#请输入角色名称"`
	Permission []string `json:"employee_no"  v:"required#请输入权限"`
}

type YlMyRoleAddRes struct {
	RoleId int64 `json:"role_id,omitempty"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type YlMyRoleEditReq struct {
	g.Meta `path:"/account/role/edit" tags:"角色" method:"post" summary:"创建角色"  auth:"res:YlMy:u"`

	RoleId     int64    `json:"role_id"      v:"required#请输入角色编号"`
	RoleName   string   `json:"role_name"    v:"required#请输入角色名称"`
	Permission []string `json:"employee_no"  v:"required#请输入权限"`
}

type YlMyRoleEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type YlMyRoleListReq struct {
	g.Meta `path:"/account/role/list" tags:"角色" method:"get" summary:"创建角色"  auth:"res:YlMy:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"asc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"role_sort"   v:"required|in:role_sort"             dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search"` // 搜索
}

type YlMyRoleListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type YlMyRoleReq struct {
	g.Meta `path:"/account/role" tags:"角色" method:"get" summary:"创建角色"  auth:"res:YlMy:r"`

	RoleId int64 `json:"role_id"      v:"required#请输入角色编号"`
}

type YlMyRoleRes entity.StoreRole
