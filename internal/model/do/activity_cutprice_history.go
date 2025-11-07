package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ActivityCutpriceHistory is the golang structure of table marketing_activity_cutprice_history for DAO operations like Where/Data.
type ActivityCutpriceHistory struct {
	g.Meta      `orm:"table:marketing_activity_cutprice_history, do:true"`
	AchId       interface{} // 砍价历史编号
	ActivityId  interface{} // 活动编号
	UserId      interface{} // 砍价用户
	AchPrice    interface{} // 砍掉价格
	AchDatetime interface{} // 砍价时间
	AcId        interface{} // 砍价编号
}

type ActivityCutpriceHistoryListInput struct {
	ml.BaseList
	Where ActivityCutpriceHistory // 查询条件
}

type ActivityCutpriceHistoryListOutput struct {
	Items   []*entity.ActivityCutpriceHistory // 列表
	Page    int                               // 分页号码
	Total   int                               // 总页数
	Records int                               // 数据总数
	Size    int                               // 单页数量
}

type ActivityCutpriceHistoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
