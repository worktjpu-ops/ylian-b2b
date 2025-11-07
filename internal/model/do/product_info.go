package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductInfo is the golang structure of table pt_product_info for DAO operations like Where/Data.
type ProductInfo struct {
	g.Meta                 `orm:"table:pt_product_info, do:true"`
	ProductId              interface{} // 产品编号
	ProductAssist          interface{} // 属性(JSON) - 辅助属性及VAL
	ProductSpec            interface{} // @废弃 规格(JSON)-规格、规格值、goods_id  规格不需要全选就可以添加对应数据[{'id' : spec_id, 'name' : spec_name, 'item':[{'id' : spec_item_id, 'name' : spec_item_name}, {'id' : spec_item_id, 'name' : spec_item_name}]},{'id' : spec_id, 'name' : spec_name, 'item':[{'id' : spec_item_id, 'name' : spec_item_name}, {'id' : spec_item_id, 'name' : spec_item_name}]}]
	ProductDetail          interface{} // 商品描述
	ProductMetaTitle       interface{} // Meta Tag 标题
	ProductMetaDescription interface{} // Meta Tag 描述
	ProductMetaKeyword     interface{} // Meta Tag 关键字
	SpecIds                interface{} // @废弃 规格类别编号
}

type ProductInfoListInput struct {
	ml.BaseList
	Where ProductInfo // 查询条件
}

type ProductInfoListOutput struct {
	Items   []*entity.ProductInfo // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type ProductInfoListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
