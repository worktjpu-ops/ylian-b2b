package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 创建员工
// ---------------------------------------------------------------------------------------------------------------------

type SellerEmployeeAddReq struct {
	UserName    string `json:"username" v:"required#请输入登录账号"`
	Phone       string `json:"phone"    v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	EmployeeNo  string `json:"employee_no"`

	BindSelfRoleKey []string `json:"bind_self_role_key"    v:"required#请选择角色"`
	//BindStoreId []uint   `json:"bind_store_id" v:"required#请输入店铺编号"`
}

type SellerMyEmployeeAddReq struct {
	g.Meta `path:"/account/employee/add" tags:"员工" method:"post" summary:"创建员工"  auth:"res:SellerEmployee:c"`

	SellerEmployeeAddReq
}

type SellerMyEmployeeAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyEmployeeEditReq struct {
	g.Meta `path:"/account/employee/edit" tags:"员工" method:"post" summary:"创建员工"  auth:"res:SellerEmployee:u"`

	EmployeeId int64 `json:"employee_id"    v:"required#请输入员工编号"` // 员工编号
	UserId     uint  `json:"user_id"        v:"required#请输入用户编号"` // 用户编号
	SellerEmployeeAddReq
}

type SellerMyEmployeeEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 删除员工信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyEmployeeRemoveReq struct {
	g.Meta `path:"/account/employee/remove" tags:"员工" method:"post" summary:"创建员工"  auth:"res:SellerEmployee:d"`

	Ids []int64 `json:"ids" v:"required#请输入ID"`
}

type SellerMyEmployeeRemoveRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyEmployeeListReq struct {
	g.Meta `path:"/account/employee/list" tags:"员工" method:"get" summary:"创建员工"  auth:"res:SellerEmployee:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search"` // 搜索
}

type SellerMyEmployeeListRes model.MyEmployeeListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type SellerMyEmployeeReq struct {
	g.Meta `path:"/account/employee" tags:"员工" method:"get" summary:"创建员工"  auth:"res:SellerEmployee:r"`

	EmployeeId int64 `json:"employee_id"    v:"required#请输入员工编号"` // 员工编号
}

type SellerMyEmployeeRes model.EmployeeDetailVo
