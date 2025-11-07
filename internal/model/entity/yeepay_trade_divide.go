// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// YeepayTradeDivide is the golang structure for table yeepay_trade_divide.
type YeepayTradeDivide struct {
	Pid                  int64       `json:"pid"                     orm:"pid"                     `       // 自增 id
	StoreId              int64       `json:"store_id"                orm:"store_id"                `       // 店铺 id
	OrderId              string      `json:"order_id"                orm:"order_id"                `       // 订单 id
	DivideRequestId      string      `json:"divide_request_id"       orm:"divide_request_id"       `       // 商户分账请求号
	MerchantNo           string      `json:"merchant_no"             orm:"merchant_no"             `       // 商户号
	Amount               float64     `json:"amount"                  orm:"amount"                  `       // 商户分账金额
	DivideDetailNo       string      `json:"divide_detail_no"           orm:"divide_detail_no"           ` // 易宝分账明细单号
	DivideDetail         string      `json:"divide_detail"           orm:"divide_detail"           `       // 分账详情 divideDetailNo:易宝分账明细单号 ledgerNo  分账接收方编号 amount 分账金额 divideDetailDesc 分账说明
	Status               string      `json:"status"                  orm:"status"                  `       // 分账状态
	YopCreateDate        string      `json:"yop_create_date"         orm:"yop_create_date"         `       // 分账申请时间
	YopDivideSuccessDate string      `json:"yop_divide_success_date" orm:"yop_divide_success_date" `       // 分账完成时间
	CreatedAt            *gtime.Time `json:"created_at"              orm:"created_at"              `       // 创建时间
	UpdatedAt            *gtime.Time `json:"updated_at"              orm:"updated_at"              `       // 更新时间
}
