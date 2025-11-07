package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 创建角色
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyRoleAddReq struct {
	g.Meta `path:"/account/role/add" tags:"角色" method:"post" summary:"创建角色"  auth:"res:BuyerRole:c"`

	RoleName   string   `json:"role_name"    v:"required#请输入角色名称"`
	Permission []string `json:"employee_no"  v:"required#请输入权限"`
}

type BuyerMyRoleAddRes struct {
	RoleId int64 `json:"role_id,omitempty"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyRoleEditReq struct {
	g.Meta `path:"/account/role/edit" tags:"角色" method:"post" summary:"创建角色"  auth:"res:BuyerRole:u"`

	RoleId     int64    `json:"role_id"      v:"required#请输入角色编号"`
	RoleName   string   `json:"role_name"    v:"required#请输入角色名称"`
	Permission []string `json:"employee_no"  v:"required#请输入权限"`
}

type BuyerMyRoleEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyRoleListReq struct {
	g.Meta `path:"/account/role/list" tags:"角色" method:"get" summary:"创建角色"  auth:"res:BuyerRole:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"asc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"role_sort"   v:"required|in:role_sort"             dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search"` // 搜索
}

type BuyerMyRoleListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑角色信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyRoleReq struct {
	g.Meta `path:"/account/role" tags:"角色" method:"get" summary:"创建角色"  auth:"res:BuyerRole:r"`

	RoleId int64 `json:"role_id"      v:"required#请输入角色编号"`
}

type BuyerMyRoleRes entity.StoreRole
