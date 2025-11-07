// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreEmployeeScope is the golang structure for table store_employee_scope.
type StoreEmployeeScope struct {
	Id        int64       `json:"id"         orm:"id"         ` // 主键
	StoreId   int64       `json:"store_id"   orm:"store_id"   ` // 供应商编码
	UserId    int64       `json:"user_id"    orm:"user_id"    ` // 员工编码
	ScopeObj  string      `json:"scope_obj"  orm:"scope_obj"  ` // 范围对象
	ScopeVal  int64       `json:"scope_val"  orm:"scope_val"  ` // 范围值
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
