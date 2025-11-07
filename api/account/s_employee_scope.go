package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 分配资源
// ---------------------------------------------------------------------------------------------------------------------

// SellerEmployeeScopeReq 员工分配资源
type SellerEmployeeScopeReq struct {
	g.Meta `path:"/account/employee/scope" tags:"员工" method:"post" summary:"给员工分配资源" auth:"res:SellerEmployee:u"`

	model.AddEmployeeScopeInput
}

// SellerEmployeeScopeRes 员工分配资源响应
type SellerEmployeeScopeRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 分组树
// ---------------------------------------------------------------------------------------------------------------------

// SellerGetEmployeeScopeReq 获取员工分配资源
type SellerGetEmployeeScopeReq struct {
	g.Meta `path:"/account/employee/scope" tags:"员工" method:"get" summary:"获取员工分配资源" auth:"res:SellerEmployee:r"`

	UserId uint `json:"user_id"   v:"required#请输入用户ID"`
}

// SellerGetEmployeeScopeRes 获取员工分配资源响应
type SellerGetEmployeeScopeRes model.EmployeeScope
