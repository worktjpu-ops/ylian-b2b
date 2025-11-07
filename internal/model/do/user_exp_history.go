package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserExpHistory is the golang structure of table pay_user_exp_history for DAO operations like Where/Data.
type UserExpHistory struct {
	g.Meta      `orm:"table:pay_user_exp_history, do:true"`
	ExpLogId    interface{} //
	ExpKindId   interface{} // 类型(ENUM):1-获取;2-消耗
	ExpTypeId   interface{} // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId      interface{} // 会员编号
	ExpLogValue interface{} // 可用经验
	UserExp     interface{} // 当前经验
	ExpLogTime  *gtime.Time // 创建时间
	ExpLogDesc  interface{} // 描述
	StoreId     interface{} // 所属店铺
	ExpLogDate  *gtime.Time // 获得经验的日期
}

type UserExpHistoryListInput struct {
	ml.BaseList
	Where UserExpHistory // 查询条件
}

type UserExpHistoryListOutput struct {
	Items   []*entity.UserExpHistory // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type UserExpHistoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
