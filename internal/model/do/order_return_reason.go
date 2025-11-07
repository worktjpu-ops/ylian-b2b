package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderReturnReason is the golang structure of table trade_order_return_reason for DAO operations like Where/Data.
type OrderReturnReason struct {
	g.Meta           `orm:"table:trade_order_return_reason, do:true"`
	ReturnReasonId   interface{} // 售后编号
	ReturnReasonName interface{} // 售后理由
	ReturnReasonSort interface{} // 售后排序
}

type OrderReturnReasonListInput struct {
	ml.BaseList
	Where OrderReturnReason // 查询条件
}

type OrderReturnReasonListOutput struct {
	Items   []*entity.OrderReturnReason // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}

type OrderReturnReasonListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
