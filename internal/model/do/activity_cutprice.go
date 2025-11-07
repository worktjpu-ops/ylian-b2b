package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ActivityCutprice is the golang structure of table marketing_activity_cutprice for DAO operations like Where/Data.
type ActivityCutprice struct {
	g.Meta          `orm:"table:marketing_activity_cutprice, do:true"`
	AcId            interface{} // 砍价编号
	ActivityId      interface{} // 砍价商品编号
	UserId          interface{} // 用户编号
	AcSalePrice     interface{} // 砍价后价格
	AcDatetime      interface{} // 创建时间
	OrderId         interface{} // 订单号
	AcMixLimitPrice interface{} // 砍价底价
	AcNum           interface{} // 砍价人数
	Version         interface{} // 版本
}

type ActivityCutpriceListInput struct {
	ml.BaseList
	Where ActivityCutprice // 查询条件
}

type ActivityCutpriceListOutput struct {
	Items   []*entity.ActivityCutprice // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}

type ActivityCutpriceListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
