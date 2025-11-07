package analytics

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// TotalTradeUserReq 交易采购商数据
type TotalTradeUserReq struct {
	g.Meta `path:"/analytics/trade/user" tags:"首页统计" method:"get" summary:"活跃采购商数"   auth:"res:YlStat:r"`
	model.TimeRange
	model.PaginationInput
}

type TotalTradeUserRes model.AnalyticsTotalTradeUserOutput

// TotalTradeSellerReq 交易供应商数据
type TotalTradeSellerReq struct {
	g.Meta `path:"/analytics/trade/seller" tags:"首页统计" method:"get" summary:"活跃供应商数"    auth:"res:YlStat:r"`
	model.TimeRange
	model.PaginationInput
}

type TotalTradeSellerRes model.AnalyticsTotalTradeUserOutput

// OrderTopSellerReq 交易供应商数据
type OrderTopSellerReq struct {
	g.Meta `path:"/analytics/order/top/seller" tags:"首页统计" method:"get" summary:"Top10供应商"    auth:"res:YlStat:r"`
	model.TimeRange
}

type OrderTopSellerRes model.AnalyticsOrderTopUserOutput

type OrderTopBuyerReq struct {
	g.Meta `path:"/analytics/order/top/buyer" tags:"首页统计" method:"get" summary:"Top10采购商"    auth:"res:YlStat:r"`
	model.TimeRange
}

type OrderTopBuyerRes model.AnalyticsOrderTopUserOutput
