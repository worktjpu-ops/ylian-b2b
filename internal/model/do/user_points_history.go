package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserPointsHistory is the golang structure of table pay_user_points_history for DAO operations like Where/Data.
type UserPointsHistory struct {
	g.Meta          `orm:"table:pay_user_points_history, do:true"`
	PointsLogId     interface{} // 记录编号
	PointsKindId    interface{} // 类型(ENUM):1-获取积分;2-消费积分;
	PointsTypeId    interface{} // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId          interface{} // 会员编号
	PointsLogPoints interface{} // 可用积分
	UserPoints      interface{} // 当前积分
	PointsLogTime   interface{} // 创建时间
	PointsLogDesc   interface{} // 描述
	StoreId         interface{} // 所属店铺
	PointsLogDate   *gtime.Time // 积分日期
	UserIdOther     interface{} // 交互会员
	PointsLogState  interface{} // 领取状态(BOOL):0-未领取;1-已领取
	ExtId           interface{} // 关联单号
}

type UserPointsHistoryListInput struct {
	ml.BaseList
	Where UserPointsHistory // 查询条件
}

type UserPointsHistoryListOutput struct {
	Items   []*entity.UserPointsHistory // 列表
	Page    int                         // 分页号码
	Total   int                         // 总页数
	Records int                         // 数据总数
	Size    int                         // 单页数量
}

type UserPointsHistoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
