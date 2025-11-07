package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 地图轨迹查
// ---------------------------------------------------------------------------------------------------------------------

type SellerLogisticsTrackReq struct {
	g.Meta `path:"/trade/logistics/track" tags:"货流追踪" method:"get" summary:"地图轨迹查询接口" auth:"res:SellerShippingAddress:u"`

	LogisticId string `json:"logistic_id"          v:"required#请输入出货单编号"` // 出货单编号
}
type SellerLogisticsTrackRes model.LogisticsTrackOutput

// ---------------------------------------------------------------------------------------------------------------------
// 地图轨迹查
// ---------------------------------------------------------------------------------------------------------------------

type SellerLogisticsMapSubTrackReq struct {
	g.Meta `path:"/trade/logistics/mapSub" tags:"货流追踪" method:"post" summary:"地图轨迹查询接口"`

	LogisticId string `json:"logistic_id"          v:"required#请输入出货单编号"` // 出货单编号
}
type SellerLogisticsMapSubTrackRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 地图轨迹推送
// ---------------------------------------------------------------------------------------------------------------------

type SellerLogisticsPollTrackReq struct {
	g.Meta `path:"/trade/logistics/mapPoll" tags:"货流追踪" method:"post" summary:"地图轨迹推送接口" auth:"unauthorized"`

	model.Kd100MapPollReq
}

type SellerLogisticsPollTrackRes model.Kd100RespMsg
