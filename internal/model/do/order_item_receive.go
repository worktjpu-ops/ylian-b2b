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

// OrderItemReceive is the golang structure of table trade_order_item_receive for DAO operations like Where/Data.
type OrderItemReceive struct {
	g.Meta            `orm:"table:trade_order_item_receive, do:true"`
	ReceiveItemId     interface{} // 收货编号
	OrderId           interface{} // 订单编号
	OrderItemId       interface{} // 订单编号
	BuyerId           interface{} // 收货人编号
	BuyerStoreId      interface{} // 买家店铺编号
	StoreId           interface{} // 卖家店铺编号
	ProductId         interface{} // 产品编号
	ProductName       interface{} // 商品名称
	ItemId            interface{} // 货品编号
	ItemName          interface{} // 商品名称
	OrderItemQuantity interface{} // 商品数量
	ReceiveQuantity   interface{} // 商品收货数量
	CreatedAt         *gtime.Time //
	UpdatedAt         *gtime.Time //
}

type OrderItemReceiveListInput struct {
	ml.BaseList
	Where OrderItemReceive // 查询条件
}

type OrderItemReceiveListOutput struct {
	Items   []*entity.OrderItemReceive // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
