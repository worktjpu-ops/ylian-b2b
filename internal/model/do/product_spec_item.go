package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductSpecItem is the golang structure of table pt_product_spec_item for DAO operations like Where/Data.
type ProductSpecItem struct {
	g.Meta       `orm:"table:pt_product_spec_item, do:true"`
	SpecItemId   interface{} // 规格值编号
	ItemId       interface{} // 商品SKU编号
	ProductId    interface{} // 产品编号
	StoreId      interface{} // 店铺编号
	SpecId       interface{} // 规格编号
	SpecItemName interface{} // 规格值名称
}

type ProductSpecItemListInput struct {
	ml.BaseList
	Where ProductSpecItem // 查询条件
}

type ProductSpecItemListOutput struct {
	Items   []*entity.ProductSpecItem // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}
