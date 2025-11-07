package analytics

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// SellerTradeUserReq 交易用户数据
type SellerTradeUserReq struct {
	g.Meta `path:"/analytics/trade/user" tags:"看数据" method:"get" summary:"活跃客户" auth:"res:SellerStat:r"`
	model.TimeRange
	model.PaginationInput
}

type SellerTradeUserRes model.AnalyticsTradeUserOutput

// SellerTradeUserCountReq 交易用户时间统计
type SellerTradeUserCountReq struct {
	g.Meta `path:"/analytics/trade/user/count" tags:"看数据" method:"get" summary:"交易客户时间分布" auth:"res:SellerStat:r"`
}

type SellerTradeUserCountRes []model.AnalyticsCountItem

// SellerFollowMeCountReq 关注未交易用户时间统计
type SellerFollowMeCountReq struct {
	g.Meta `path:"/analytics/follow/store/count" tags:"看数据" method:"get" summary:"未交易的关注客户时间分布" auth:"res:SellerStat:r"`
}

type SellerFollowMeCountRes []model.AnalyticsCountItem

// SellerFollowMeReq 关注未交易用户列表
type SellerFollowMeReq struct {
	g.Meta `path:"/analytics/follow/store" tags:"看数据" method:"get" summary:"未交易的关注客户列表" auth:"res:SellerStat:r"`
	model.TimeRange
	model.PaginationInput
}

type SellerFollowMeRes model.AnalyticsSellerFollowMeOutput

// SellerBrowseMeReq 关注未交易用户列表
type SellerBrowseMeReq struct {
	g.Meta `path:"/analytics/browse/store" tags:"看数据" method:"get" summary:"未交易的浏览客户列表" auth:"res:SellerStat:r"`
	model.TimeRange
	model.PaginationInput
}

type SellerBrowseMeRes model.AnalyticsSellerBrowseMeOutput

// SellerStockWarnReq 库存告警
type SellerStockWarnReq struct {
	g.Meta `path:"/analytics/stock/warn" tags:"看数据" method:"get" summary:"库存告警列表" auth:"res:SellerStat:r"`
	model.PaginationInput
}

type SellerStockWarnRes model.AnalyticsSellerStockWarnOutput
