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

// ProductUnit is the golang structure of table pt_product_unit for DAO operations like Where/Data.
type ProductUnit struct {
	g.Meta      `orm:"table:pt_product_unit, do:true"`
	UnitId      interface{} // 规格值编号
	StoreId     interface{} // 商品分类
	UnitName    interface{} // 单位名称
	UnitSort    interface{} // 排序
	UnitEnable  interface{} // 是否启用
	UnitBuildIn interface{} //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}

type ProductUnitListInput struct {
	ml.BaseList
	Where ProductUnit // 查询条件
}

type ProductUnitListOutput struct {
	Items   []*entity.ProductUnit // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}
