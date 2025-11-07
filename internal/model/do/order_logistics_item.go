// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderLogisticsItem is the golang structure of table trade_order_logistics_item for DAO operations like Where/Data.
type OrderLogisticsItem struct {
	g.Meta          `orm:"table:trade_order_logistics_item, do:true"`
	LogisticsItemId interface{} // 物流详情编号
	LogisticId      interface{} // 出货单编号
	StoreId         interface{} //
	OrderId         interface{} // 订单编号
	OrderItemId     interface{} // 订单项编号
	LogisticState   interface{} // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	Remark          interface{} // 备注
	ShippingType    interface{} // 发货类型：all 全部发货；part 部分发货
	Quantity        interface{} // 发货数量
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
}

type OrderLogisticsItemListInput struct {
	ml.BaseList
	Where OrderLogisticsItem // 查询条件
}

type OrderLogisticsItemListOutput struct {
	Items   []*entity.OrderLogisticsItem // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}
