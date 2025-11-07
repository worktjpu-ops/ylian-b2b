package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductAssistIndex is the golang structure of table pt_product_assist_index for DAO operations like Where/Data.
type ProductAssistIndex struct {
	g.Meta               `orm:"table:pt_product_assist_index, do:true"`
	ProductAssistIndexId interface{} // product_id-assist_id
	ProductId            interface{} // 商品公共表编号
	AssistId             interface{} // 属性编号
	AssistItemId         interface{} // 属性值(DOT)
}

type ProductAssistIndexListInput struct {
	ml.BaseList
	Where ProductAssistIndex // 查询条件
}

type ProductAssistIndexListOutput struct {
	Items   []*entity.ProductAssistIndex // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}

type ProductAssistIndexListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
