package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductAssist is the golang structure of table pt_product_assist for DAO operations like Where/Data.
type ProductAssist struct {
	g.Meta         `orm:"table:pt_product_assist, do:true"`
	AssistId       interface{} // 辅助属性编号
	AssistName     interface{} // 辅助属性名称
	TypeId         interface{} // 所属类型编号
	CategoryId     interface{} // 分类编号:只在后台快捷定位中起作用
	AssistItem     interface{} // 辅助属性选项(DOT)
	AssistFormat   interface{} // 显示类型(LIST):select-select;checkbox-checkbox;radio-radio;text-text;
	AssistIsSearch interface{} // 是否被搜索(BOOL):0-不搜索; 1-搜索
	AssistSort     interface{} // 辅助属性排序
}

type ProductAssistListInput struct {
	ml.BaseList
	Where ProductAssist // 查询条件
}

type ProductAssistListOutput struct {
	Items   []*entity.ProductAssist // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}

type ProductAssistListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
