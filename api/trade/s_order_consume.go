package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 订单交易信息接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderConsumeTradeReq struct {
	g.Meta `path:"/trade/order/consumeTrade" tags:"库存" method:"get" summary:"订单交易信息接口" auth:"res:SellerOrder:r"`

	OrderId string `json:"order_id"       v:"required#请输入订单编号"   dc:"订单编号"`
}

type SellerOrderConsumeTradeRes model.OrderConsumeTradeOutput
