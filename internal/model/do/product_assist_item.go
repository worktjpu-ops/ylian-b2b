package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductAssistItem is the golang structure of table pt_product_assist_item for DAO operations like Where/Data.
type ProductAssistItem struct {
	g.Meta         `orm:"table:pt_product_assist_item, do:true"`
	AssistItemId   interface{} // 选项编号
	AssistItemName interface{} // 选项名称
	AssistId       interface{} // 属性编号
	AssistItemSort interface{} // 选项排序
}

type ProductAssistItemListInput struct {
	ml.BaseList
	Where ProductAssistItem // 查询条件
}

type ProductAssistItemListOutput struct {
	Items   []*entity.ProductAssistItem // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}

type ProductAssistItemListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
