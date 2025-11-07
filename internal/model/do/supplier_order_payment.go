// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SupplierOrderPayment is the golang structure of table trade_supplier_order_payment for DAO operations like Where/Data.
type SupplierOrderPayment struct {
	g.Meta        `orm:"table:trade_supplier_order_payment, do:true"`
	PayId         interface{} // id
	StoreId       interface{} // 所属店铺
	UserId        interface{} // 操作用户
	OrderId       interface{} // 订单 id
	Amount        interface{} // 支付金额
	PayTime       *gtime.Time // 付款时间
	PayType       interface{} // 支付方式 现金，银行卡
	Enable        interface{} // 是否作废
	Remark        interface{} // 备注
	VoidRemark    interface{} // 作废备注
	FundAccountId interface{} // 资金账户 id
	RecordId      interface{} // 记录 id
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
}
