package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 创建员工
// ---------------------------------------------------------------------------------------------------------------------

type EmployeeAddReq struct {
	UserName    string `json:"username" v:"required#请输入登录账号"`
	Phone       string `json:"phone"    v:"required|phone#请输入手机号|手机号格式错误"`
	CountryCode string `json:"country_code" d:"+86" v:"required#请输入国家码"`
	EmployeeNo  string `json:"employee_no"`

	BindRoleKey []string `json:"bind_role_key"  v:"required#请选择角色"`
	BindStoreId []uint   `json:"bind_store_id" v:"required#请输入店铺编号"`
}

type BuyerMyEmployeeAddReq struct {
	g.Meta `path:"/account/employee/add" tags:"员工" method:"post" summary:"创建员工"  auth:"res:BuyerEmployee:c"`

	EmployeeAddReq
}

type BuyerMyEmployeeAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyEmployeeEditReq struct {
	g.Meta `path:"/account/employee/edit" tags:"员工" method:"post" summary:"编辑员工"  auth:"res:BuyerEmployee:u"`

	EmployeeId int64 `json:"employee_id"    v:"required#请输入员工编号"` // 员工编号
	UserId     uint  `json:"user_id"        v:"required#请输入用户编号"` // 用户编号
	EmployeeAddReq
}

type BuyerMyEmployeeEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 删除员工信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyEmployeeRemoveReq struct {
	g.Meta `path:"/account/employee/remove" tags:"员工" method:"post" summary:"删除员工"  auth:"res:BuyerEmployee:d"`

	Ids []int64 `json:"ids" v:"required#请输入ID"`
}

type BuyerMyEmployeeRemoveRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyEmployeeListReq struct {
	g.Meta `path:"/account/employee/list" tags:"员工" method:"get" summary:"员工列表"  auth:"res:BuyerEmployee:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at"            dc:"排序字段" `

	model.TimeRange
	Search string `json:"search"      v:"y_search" dc:"员工编号"` // 搜索
}

type BuyerMyEmployeeListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 编辑员工信息
// ---------------------------------------------------------------------------------------------------------------------

type BuyerMyEmployeeReq struct {
	g.Meta `path:"/account/employee" tags:"员工" method:"get" summary:"单个员工详情"  auth:"res:BuyerEmployee:r"`

	EmployeeId int64 `json:"employee_id"    v:"required#请输入员工编号"` // 员工编号
}

type BuyerMyEmployeeRes model.EmployeeDetailVo
