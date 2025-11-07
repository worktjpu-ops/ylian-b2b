package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SellerOffLineBankReq 供应商线下银行支付
type SellerOffLineBankReq struct {
	g.Meta `path:"/pay/consumeDeposit/offLineBankPay" tags:"支付" method:"post" summary:"供应商线下银行支付" auth:"res:SellerOrderPay:c"`

	OrderId     []string    `json:"order_id" v:"required#请输入订单编号"  dc:"订单编号"` //订单编号
	BankID      int64       `json:"bank_id"                                `  // 账户ID
	PayTime     *gtime.Time `json:"pay_time"`
	PayRemark   string      `json:"pay_remark"`
	PayAmount   float64     `json:"pay_amount"`
	PayDiscount float64     `json:"pay_discount"`
}
type SellerOffLineBankRes struct {
	OrderId string `json:"order_id"`             // 订单编号(DOT)
	Paid    bool   `json:"paid" default:"false"` // 订单已支付完成
	Code    int    `json:"code" default:"0"`     // 101：需要支付密码
}

// SellerOffLineCashReq 供应商线下现金支付
type SellerOffLineCashReq struct {
	g.Meta `path:"/pay/consumeDeposit/offLineCashPay" tags:"支付" method:"post" summary:"供应商线下现金支付" auth:"res:SellerOrderPay:c"`

	OrderId     []string    `json:"order_id" v:"required#请输入订单编号"  dc:"订单编号"` //订单编号
	PayTime     *gtime.Time `json:"pay_time"`
	PayRemark   string      `json:"pay_remark"`
	PayAmount   float64     `json:"pay_amount"`
	PayDiscount float64     `json:"pay_discount"`
}
type SellerOffLineCashRes struct {
	OrderId string `json:"order_id"`             // 订单编号(DOT)
	Paid    bool   `json:"paid" default:"false"` // 订单已支付完成
	Code    int    `json:"code" default:"0"`     // 101：需要支付密码
}
