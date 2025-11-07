// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductSpuGroup is the golang structure of table pt_product_item_group for DAO operations like Where/Data.
type ProductSpuGroup struct {
	g.Meta    `orm:"table:pt_product_item_group, do:true"`
	ProductId interface{} // 商品编码
	GroupId   interface{} // 标签编码
}

type ProductSpuGroupListInput struct {
	ml.BaseList
	Where ProductSpuGroup // 查询条件
}

type ProductSpuGroupListOutput struct {
	Items   []*entity.ProductSpuGroup // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}
