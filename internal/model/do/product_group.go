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

// ProductGroup is the golang structure of table pt_product_group for DAO operations like Where/Data.
type ProductGroup struct {
	g.Meta        `orm:"table:pt_product_group, do:true"`
	GroupId       interface{} // 分类编号
	StoreId       interface{} //
	GroupParentId interface{} // 分类父编号
	GroupName     interface{} // 分类名称
	GroupImage    interface{} // 分类图片
	GroupSort     interface{} // 排序
	GroupIsEnable interface{} // 是否启用(BOOL):0-不显示;1-显示
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
	IsBuiltIn     interface{} // 是否内置分组
}

type ProductGroupListInput struct {
	ml.BaseList
	Where ProductGroup // 查询条件
}

type ProductGroupListOutput struct {
	Items   []*entity.ProductGroup // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}
