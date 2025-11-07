// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderSub is the golang structure of table trade_order_sub for DAO operations like Where/Data.
type OrderSub struct {
	g.Meta       `orm:"table:trade_order_sub, do:true"`
	OrderSubId   interface{} // 子订单编号
	OrderId      interface{} // 订单编号
	BuyerId      interface{} // 买家编号
	BuyerStoreId interface{} // 买家店铺编号
	StoreId      interface{} // 卖家店铺编号
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
}
