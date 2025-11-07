package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderBase is the golang structure for table order_base.
type OrderBase struct {
	OrderId            string      `json:"order_id"             orm:"order_id"             ` // 订单编号
	OrderNumber        string      `json:"order_number"         orm:"order_number"         ` // 订单编号
	OrderTime          *gtime.Time `json:"order_time"           orm:"order_time"           ` // 下单时间
	OrderProductAmount float64     `json:"order_product_amount" orm:"order_product_amount" ` // 商品原价总和:商品发布原价
	OrderPaymentAmount float64     `json:"order_payment_amount" orm:"order_payment_amount" ` // 应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee
	CurrencyId         uint        `json:"currency_id"          orm:"currency_id"          ` // 货币编号
	CurrencySymbolLeft string      `json:"currency_symbol_left" orm:"currency_symbol_left" ` // 左符号
	BuyerId            uint        `json:"buyer_id"             orm:"buyer_id"             ` // 买家编号
	BuyerStoreId       uint        `json:"buyer_store_id"       orm:"buyer_store_id"       ` // 店铺编号
	StoreId            uint        `json:"store_id"             orm:"store_id"             ` // 店铺编号
	StoreName          string      `json:"store_name"           orm:"store_name"           ` // 店铺名称
	BuyerNickname      string      `json:"buyer_nickname"       orm:"buyer_nickname"       ` // 买家昵称
	OrderStateId       uint        `json:"order_state_id"       orm:"order_state_id"       ` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	CreatedAt          *gtime.Time `json:"created_at"           orm:"created_at"           ` //
	UpdatedAt          *gtime.Time `json:"updated_at"           orm:"updated_at"           ` //
	ReturnStateId      uint        `json:"return_state_id"      orm:"return_state_id"      ` // 售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）
	SellerId           uint        `json:"seller_id"            orm:"seller_id"            ` // 供应商制单人
	SellerNickname     string      `json:"seller_nickname"      orm:"seller_nickname"      ` // 卖家昵称
	EmployeeId         uint        `json:"employee_id"          orm:"employee_id"          ` // 供应商业务员
	EmployeeNickname   string      `json:"employee_nickname"    orm:"employee_nickname"    ` // 业务员昵称
}
