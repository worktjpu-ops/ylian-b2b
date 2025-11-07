package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderLogistics is the golang structure of table trade_order_logistics for DAO operations like Where/Data.
type OrderLogistics struct {
	g.Meta          `orm:"table:trade_order_logistics, do:true"`
	LogisticId      interface{} // 出货单编号
	StoreId         interface{} //
	OrderId         interface{} // 订单编号
	LogisticState   interface{} // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	DeliveryTypeId  interface{} // 配送方式
	ExpressNum      interface{} // 快递单号
	ExpressId       interface{} // 快递编号
	ExpressName     interface{} // 快递名称
	LogisticsSrv    interface{} // 物流查询服务公司：快递100
	LogisticsState  interface{} // 物流状态
	LogisticsRemark interface{} // 物流备注
	Other           interface{} //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
	StockBillId     interface{} // 出库单编号
}

type OrderLogisticsListInput struct {
	ml.BaseList
	Where OrderLogistics // 查询条件
}

type OrderLogisticsListOutput struct {
	Items   []*entity.OrderLogistics // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type OrderLogisticsListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
