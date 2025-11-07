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

// StoreEmployee is the golang structure of table shop_store_employee for DAO operations like Where/Data.
type StoreEmployee struct {
	g.Meta       `orm:"table:shop_store_employee, do:true"`
	EmployeeId   interface{} // 卖家编号
	StoreId      interface{} // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	UserId       interface{} // 员工编号
	StoreGroupId interface{} // 集团组织编码
	EmployeeNo   interface{} // 员工编码
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}
type StoreEmployeeListInput struct {
	ml.BaseList
	Where StoreEmployee // 查询条件
}

type StoreEmployeeListOutput struct {
	Items   []*entity.StoreEmployee // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}
