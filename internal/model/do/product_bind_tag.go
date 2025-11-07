// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductBindTag is the golang structure of table pt_product_bind_tag for DAO operations like Where/Data.
type ProductBindTag struct {
	g.Meta    `orm:"table:pt_product_bind_tag, do:true"`
	ProductId interface{} // 商品编码
	TagId     interface{} // 标签编码
}

type ProductBindTagListInput struct {
	ml.BaseList
	Where ProductBindTag // 查询条件
}

type ProductBindTagListOutput struct {
	Items   []*entity.ProductBindTag // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}
