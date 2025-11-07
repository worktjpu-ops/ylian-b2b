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

// StoreEmployeeScope is the golang structure of table shop_store_employee_scope for DAO operations like Where/Data.
type StoreEmployeeScope struct {
	g.Meta    `orm:"table:shop_store_employee_scope, do:true"`
	Id        interface{} // 主键
	StoreId   interface{} // 供应商编码
	UserId    interface{} // 员工编码
	ScopeObj  interface{} // 范围对象
	ScopeVal  interface{} // 范围值
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
type StoreEmployeeScopeListInput struct {
	ml.BaseList
	Where StoreEmployeeScope // 查询条件
}

type StoreEmployeeScopeListOutput struct {
	Items   []*entity.StoreEmployeeScope // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}
