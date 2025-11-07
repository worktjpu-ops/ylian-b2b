// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreEmployee is the golang structure for table store_employee.
type StoreEmployee struct {
	EmployeeId   int64       `json:"employee_id"    orm:"employee_id"    ` // 卖家编号
	StoreId      uint        `json:"store_id"       orm:"store_id"       ` // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	UserId       int64       `json:"user_id"        orm:"user_id"        ` // 员工编号
	StoreGroupId uint        `json:"store_group_id" orm:"store_group_id" ` // 集团组织编码
	EmployeeNo   string      `json:"employee_no"    orm:"employee_no"    ` // 员工编码
	CreatedAt    *gtime.Time `json:"created_at"     orm:"created_at"     ` //
	UpdatedAt    *gtime.Time `json:"updated_at"     orm:"updated_at"     ` //
}
