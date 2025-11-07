package pay

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/utility/core/ml"
)

type SellerPayChannelReq struct {
	g.Meta `path:"/pay/channel/apply-form" tags:"支付渠道" method:"get" summary:"获取支付渠道申请表" auth:"unauthorized"`
	ml.BaseList
	IsEnable *bool `json:"is_enable"`
}

type SellerPayChannelRes struct{}
