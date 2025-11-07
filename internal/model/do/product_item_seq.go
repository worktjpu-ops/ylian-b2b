package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductItemSeq is the golang structure of table pt_product_item_seq for DAO operations like Where/Data.
type ProductItemSeq struct {
	g.Meta            `orm:"table:pt_product_item_seq, do:true"`
	ProductItemSeqId  interface{} // 编号:md5product_item_seq_val
	ProductItemSeqVal interface{} // 编号值
	ItemId            interface{} // 商品编号-SKU编号
	ProductId         interface{} // 产品编号
}

type ProductItemSeqListInput struct {
	ml.BaseList
	Where ProductItemSeq // 查询条件
}

type ProductItemSeqListOutput struct {
	Items   []*entity.ProductItemSeq // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type ProductItemSeqListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
