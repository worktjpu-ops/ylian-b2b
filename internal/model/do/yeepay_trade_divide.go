// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// YeepayTradeDivide is the golang structure of table pay_yeepay_trade_divide for DAO operations like Where/Data.
type YeepayTradeDivide struct {
	g.Meta               `orm:"table:pay_yeepay_trade_divide, do:true"`
	Pid                  interface{} // 自增 id
	StoreId              interface{} // 店铺 id
	OrderId              interface{} // 订单 id
	DivideRequestId      interface{} // 商户分账请求号
	MerchantNo           interface{} // 商户号
	Amount               interface{} // 商户分账金额
	DivideDetailNo       interface{} // 易宝分账明细单号
	DivideDetail         interface{} // 分账详情 divideDetailNo:易宝分账明细单号 ledgerNo  分账接收方编号 amount 分账金额 divideDetailDesc 分账说明
	Status               interface{} // 分账状态
	YopCreateDate        interface{} // 分账申请时间
	YopDivideSuccessDate interface{} // 分账完成时间
	CreatedAt            *gtime.Time // 创建时间
	UpdatedAt            *gtime.Time // 更新时间
}
