// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SupplierOrderPayment is the golang structure for table supplier_order_payment.
type SupplierOrderPayment struct {
	PayId         int64       `json:"pay_id"          orm:"pay_id"          ` // id
	StoreId       int64       `json:"store_id"        orm:"store_id"        ` // 所属店铺
	UserId        int64       `json:"user_id"         orm:"user_id"         ` // 操作用户
	OrderId       string      `json:"order_id"        orm:"order_id"        ` // 订单 id
	Amount        float64     `json:"amount"          orm:"amount"          ` // 支付金额
	PayTime       *gtime.Time `json:"pay_time"        orm:"pay_time"        ` // 付款时间
	PayType       string      `json:"pay_type"        orm:"pay_type"        ` // 支付方式 现金，银行卡
	Enable        bool        `json:"enable"          orm:"enable"          ` // 是否作废
	Remark        string      `json:"remark"          orm:"remark"          ` // 备注
	VoidRemark    string      `json:"void_remark"     orm:"void_remark"     ` // 作废备注
	FundAccountId int64       `json:"fund_account_id" orm:"fund_account_id" ` // 资金账户 id
	RecordId      int64       `json:"record_id"       orm:"record_id"       ` // 记录 id
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` // 更新时间
}
