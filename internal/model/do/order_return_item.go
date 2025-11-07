package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderReturnItem is the golang structure of table trade_order_return_item for DAO operations like Where/Data.
type OrderReturnItem struct {
	g.Meta                 `orm:"table:trade_order_return_item, do:true"`
	OrderReturnItemId      interface{} // 编号
	OrderId                interface{} // 订单编号
	ReturnId               interface{} // 退单号
	OrderItemId            interface{} // 订单项目编号
	ItemId                 interface{} // 商品SKU编号
	ProductId              interface{} // 产品编号
	StoreId                interface{} // 店铺编号
	BuyerUserId            interface{} // 买家编号
	BuyerStoreId           interface{} // 买家是否有店铺
	ReturnItemNum          interface{} // 退货商品数量
	ReturnStateId          interface{} // 卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消
	ReturnReasonId         interface{} // 退款理由
	ReturnItemNote         interface{} // 退货申请原因
	ReturnItemStoreRemark  interface{} // 商家备注
	ReturnItemSubtotal     interface{} // 退款总额
	ReturnItemCommisionFee interface{} // 退款佣金总额
	ReturnItemImage        interface{} // 退款凭据(DOT)
	CreatedAt              *gtime.Time //
	UpdatedAt              *gtime.Time //
}

type OrderReturnItemListInput struct {
	ml.BaseList
	Where OrderReturnItem // 查询条件
}

type OrderReturnItemListOutput struct {
	Items   []*entity.OrderReturnItem // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}
