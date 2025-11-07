package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductCategory is the golang structure of table pt_product_category for DAO operations like Where/Data.
type ProductCategory struct {
	g.Meta                 `orm:"table:pt_product_category, do:true"`
	CategoryId             interface{} // 分类编号
	CategoryParentId       interface{} // 分类父编号
	CategoryName           interface{} // 分类名称
	CategoryImage          interface{} // 分类图片
	TypeId                 interface{} // 类型编号
	CategoryCommissionRate interface{} // 分佣比例
	CategorySort           interface{} // 排序
	CategoryIsEnable       interface{} // 是否启用(BOOL):0-不显示;1-显示
}

type ProductCategoryListInput struct {
	ml.BaseList
	Where ProductCategory // 查询条件
}

type ProductCategoryListOutput struct {
	Items   []*entity.ProductCategory // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

type ProductCategoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
