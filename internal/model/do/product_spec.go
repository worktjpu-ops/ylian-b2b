package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductSpec is the golang structure of table pt_product_spec for DAO operations like Where/Data.
type ProductSpec struct {
	g.Meta    `orm:"table:pt_product_spec, do:true"`
	SpecId    interface{} // 规格编号
	ProductId interface{} // 商品编号
	StoreId   interface{} // 店铺编号
	SpecName  interface{} // 规格名称
}

type ProductSpecListInput struct {
	ml.BaseList
	Where ProductSpec // 查询条件
}

type ProductSpecListOutput struct {
	Items   []*entity.ProductSpec // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}
