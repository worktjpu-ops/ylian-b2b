package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ActivityGroupbookingHistory is the golang structure of table marketing_activity_groupbooking_history for DAO operations like Where/Data.
type ActivityGroupbookingHistory struct {
	g.Meta     `orm:"table:marketing_activity_groupbooking_history, do:true"`
	GbhId      interface{} // 拼团记录编号
	UserId     interface{} // 用户编号
	ActivityId interface{} // 团购活动编号
	GbhTime    interface{} // 参加团购时间
	OrderId    interface{} // 拼团订单
	GbId       interface{} // 参团的编号
	GbhFlag    interface{} // 是否支付(BOOL):0-未支付;1-已支付
	GbEnable   interface{} // 拼团状态(ENUM):1-成功;2-进程中;0-失败;3-未生效
}

type ActivityGroupbookingHistoryListInput struct {
	ml.BaseList
	Where ActivityGroupbookingHistory // 查询条件
}

type ActivityGroupbookingHistoryListOutput struct {
	Items   []*entity.ActivityGroupbookingHistory // 列表
	Page    int                                   // 分页号码
	Total   int                                   // 总页数
	Records int                                   // 数据总数
	Size    int                                   // 单页数量
}

type ActivityGroupbookingHistoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
