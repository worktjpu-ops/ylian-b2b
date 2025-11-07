package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ActivityGroupbooking is the golang structure of table marketing_activity_groupbooking for DAO operations like Where/Data.
type ActivityGroupbooking struct {
	g.Meta           `orm:"table:marketing_activity_groupbooking, do:true"`
	GbId             interface{} // 拼团编号
	UserId           interface{} // 创建团用户编号
	ActivityId       interface{} // 拼团活动编号
	GbDatetime       interface{} // 开团时间
	GbEndtime        interface{} // 结算时间
	GbEnable         interface{} // 拼团状态(ENUM):1-成功;2-进程中;0-失败;3-未生效
	GbAmountQuantity interface{} // 参与人数
	GbQuantity       interface{} // 成团有效数量
	Version          interface{} // 版本
}

type ActivityGroupbookingListInput struct {
	ml.BaseList
	Where ActivityGroupbooking // 查询条件
}

type ActivityGroupbookingListOutput struct {
	Items   []*entity.ActivityGroupbooking // 列表
	Page    int                            // 分页号码
	Total   int                            // 总页数
	Records int                            // 数据总数
	Size    int                            // 单页数量
}

type ActivityGroupbookingListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
