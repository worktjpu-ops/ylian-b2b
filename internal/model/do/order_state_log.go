package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderStateLog is the golang structure of table trade_order_state_log for DAO operations like Where/Data.
type OrderStateLog struct {
	g.Meta           `orm:"table:trade_order_state_log, do:true"`
	OrderStateLogId  interface{} // 状态编号
	OrderId          interface{} // 订单编号
	OrderStateId     interface{} // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStatePreId  interface{} // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStateType   interface{} // 操作类别
	OrderStateTime   *gtime.Time // 操作时间
	UserId           interface{} // 操作用户
	UserAccount      interface{} // 操作账号
	OrderStateNote   interface{} // 操作备注
	OrderStateIsSync interface{} // 是否同步(BOOL):0-否;1-是
}

type OrderStateLogListInput struct {
	ml.BaseList
	Where OrderStateLog // 查询条件
}

type OrderStateLogListOutput struct {
	Items   []*entity.OrderStateLog // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}

type OrderStateLogListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
