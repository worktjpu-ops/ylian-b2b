package service

import (
	"context"

	"yinglianai.com/internal/model"
)

type (
	IAnalyticsOrder interface {
		// 获取后台仪表盘中部柱形数据，包含[订单数据，用户数据，商品数据，销售额数据]
		GetDashboardTimeLine(ctx context.Context, input *model.TimelineInput) (model.DashBoardTimelineOutput, error)
		GetSaleOrderAmount(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
		GetOrderCustomerNumTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
		// 计算本月订单量，今日订单量，昨日订单量，以及日环比
		GetOrderNumToday(ctx context.Context) (topRes model.DashboardTopVo, err error)
		GetOrderNum(ctx context.Context, input *model.AnalyticsOrderInput) (topRes model.AnalyticsNumOutput, err error)
		// 获取订单金额
		GetOrderAmount(ctx context.Context, in *model.AnalyticsOrderInput) (*model.AnalyticsNumOutput, error)
		// 获取订单时间线
		GetOrderNumTimeline(ctx context.Context, in *model.TimelineInput) (out []*model.TimelineOutput, err error)
		// 获取订单商品数量时间线
		GetOrderItemNumTimeLine(ctx context.Context, in *model.OrderItemNumTimelineInput) (out []*model.TimelineOutput, err error)
		// 获取订单商品数量
		GetOrderItemNum(ctx context.Context, in *model.OrderItemNumTimelineInput) (*model.AnalyticsNumOutput, error)
		// 列出订单商品数量
		ListOrderItemNum(ctx context.Context, in *model.OrderItemNumTimelineInput) (out []*model.AnalyticsOrderItemNumOutput, err error)
		GetOrderTotalNumToday(ctx context.Context, in *model.AnalyticsTotalTradeUserInput) (out model.AnalyticsTradeNumVo, err error)
		GetOrderTotalAmountToday(ctx context.Context, in *model.AnalyticsTotalTradeUserInput) (out model.AnalyticsTradeAmountVo, err error)
		GetFinanceItem(ctx context.Context, in *model.AnalyticsFinanceInput) (out model.AnalyticsFinanceOutput, err error)
		// 获取订单列表
		GetOrderList(ctx context.Context, in *model.AnalyticsOrderManageInput) (out *model.AnalyticsOrderManageOutput, err error)
		// 获取订单详情
		GetOrderDetail(ctx context.Context, orderId string) (out *model.AnalyticsOrderDetailVo, err error)
	}
	IAnalyticsProduct interface {
		// 获取商品数量
		GetProductNum(ctx context.Context, input *model.AnalyticsProductInput) (*model.AnalyticsNumOutput, error)
	}
	IAnalyticsReturn interface {
		// GetReturnAmountTimeline 获取退单金额时间线
		GetReturnAmountTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
		// GetReturnNum 获取退单数量
		GetReturnNum(ctx context.Context, input *model.AnalyticsReturnInput) (*model.AnalyticsNumOutput, error)
		// GetReturnAmount 获取退单金额
		GetReturnAmount(ctx context.Context, input *model.AnalyticsReturnInput) (*model.AnalyticsNumOutput, error)
		// GetReturnNumTimeline 获取退单数量时间线
		GetReturnNumTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
		// GetReturnItemNumTimeLine 获取退单商品数量时间线
		GetReturnItemNumTimeLine(ctx context.Context, input *model.OrderItemNumTimelineInput) (out []*model.TimelineOutput, err error)
		// GetReturnItemNum 获取退单商品数量
		GetReturnItemNum(ctx context.Context, input *model.OrderItemNumTimelineInput) (*model.AnalyticsNumOutput, error)
		// ListReturnItemNum 获取退单商品数量列表
		ListReturnItemNum(ctx context.Context, input *model.OrderItemNumTimelineInput) (out []*model.AnalyticsOrderItemNumOutput, err error)
		// GetReturnCustomerNumTimeline 获取退单客户统计
		GetReturnCustomerNumTimeline(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
	}
	IAnalyticsSys interface {
		// 计算本月访问量，今日访问量，昨日访问量，以及日环比
		GetVisitor(ctx context.Context) *model.DashboardTopVo
		// 获取访问访问者数量
		GetAccessVisitorNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput
		// 获取访问数量
		GetAccessNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput
		// 获取访问项目时间线
		GetAccessItemTimeLine(ctx context.Context, input *model.AccessItemTimelineInput) (out []*model.TimelineOutput, err error)
		// 获取访问项目数量
		GetAccessItemNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput
		// 获取访问项目用户时间线
		GetAccessItemUserTimeLine(ctx context.Context, input *model.AccessItemTimelineInput) (out []*model.TimelineOutput, err error)
		// 获取访问物品用户数量
		GetAccessItemUserNum(ctx context.Context, input *model.AccessItemTimelineInput) *model.AnalyticsNumOutput
		// 获取访问者时间线
		GetAccessVisitorTimeLine(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
		// 列出访问物品
		ListAccessItem(ctx context.Context, timelineInput *model.AccessItemTimelineInput) (out []*model.AnalyticsAccessItemOutput, err error)
	}
	IAnalyticsTrade interface {
		// TradeAmount 交易总额
		SalesAmount(ctx context.Context, start int64, end int64, buyerId int64) (res interface{}, err error)
		GetTradeUserCount(ctx context.Context, in *model.AnalyticsTradeUserCountInput) (out model.AnalyticsTradeUserCountOutput, err error)
		GetTradeUser(ctx context.Context, in *model.AnalyticsTradeUserInput) (out model.AnalyticsTradeUserOutput, err error)
		GetSellerFollowMeCount(ctx context.Context, in *model.AnalyticsSellerFollowMeCountInput) (out model.AnalyticsSellerFollowMeCountOutput, err error)
		GetSellerFollowMe(ctx context.Context, in *model.AnalyticsSellerFollowMeInput) (out model.AnalyticsSellerFollowMeOutput, err error)
		GetSellerBrowseMe(ctx context.Context, in *model.AnalyticsSellerBrowseMeInput) (out model.AnalyticsSellerBrowseMeOutput, err error)
		GetSellerStockWarn(ctx context.Context, in *model.AnalyticsSellerStockWarnInput) (out model.AnalyticsSellerStockWarnOutput, err error)
		GetSellerOrderWaitShippingCount(ctx context.Context, in *model.AnalyticsSellerOrderWaitShippingCountInput) (out model.AnalyticsSellerOrderWaitShippingCountOutput, err error)
		GetSellerOrderWaitShipping(ctx context.Context, in *model.AnalyticsSellerOrderWaitShippingInput) (out model.AnalyticsSellerOrderWaitShippingOutput, err error)
		GetSellerOrderReceivableCount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableCountInput) (out model.AnalyticsSellerOrderReceivableCountOutput, err error)
		GetSellerOrderReceivable(ctx context.Context, in *model.AnalyticsSellerOrderReceivableInput) (out *model.AnalyticsSellerOrderReceivableOutput, err error)
		GetSellerOrderReceivableAmountCount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableAmountCountInput) (out model.AnalyticsSellerOrderReceivableAmountCountOutput, err error)
		GetSellerOrderReceivableAmount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableAmountInput) (out *model.AnalyticsSellerOrderReceivableAmountOutput, err error)
		GetSellerOrderReceivableBuyerCount(ctx context.Context, in *model.AnalyticsSellerOrderReceivableBuyerCountInput) (out model.AnalyticsSellerOrderReceivableBuyerCountOutput, err error)
		GetSellerOrderReceivableBuyer(ctx context.Context, in *model.AnalyticsSellerOrderReceivableBuyerInput) (out *model.AnalyticsSellerOrderReceivableBuyerOutput, err error)
		GetSellerOrderTrend(ctx context.Context, in *model.AnalyticsSellerOrderTrendInput) (out model.AnalyticsSellerOrderTrendOutput, err error)
		GetAnalyticsSellerOrderStat(ctx context.Context, in *model.AnalyticsSellerOrderStatInput) (out *model.AnalyticsSellerOrderStatOutput, err error)
		// GetSellerDashboardTotalCustomer 整体经营数据（客户维度）
		GetSellerDashboardTotalCustomer(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardTotalCustomerOutput, err error)
		// GetSellerDashboardTotalTag 整体经营数据（客群维度）
		GetSellerDashboardTotalTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardTotalTagOutput, err error)
		// GetSellerDashboardTotalCustomerTag 整体经营数据（客群+客户维度）
		GetSellerDashboardTotalCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardTotalCustomerTagOutput, err error)
		// GetSellerDashboardSalesAmountCustomer 经营流水数据（客户维度）
		GetSellerDashboardSalesAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardSalesAmountCustomerOutput, err error)
		// GetSellerDashboardSalesAmountTag 经营流水数据（客群维度）
		GetSellerDashboardSalesAmountTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardSalesAmountTagOutput, err error)
		// GetSellerDashboardSalesAmountCustomerTag 经营流水数据（客群+客户维度）
		GetSellerDashboardSalesAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardSalesAmountCustomerTagOutput, err error)
		// GetSellerDashboardRealAmountCustomer 实际收入数据（客户维度）
		GetSellerDashboardRealAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardRealAmountCustomerOutput, err error)
		// GetSellerDashboardRealAmountTag 实际收入数据（客群维度）
		GetSellerDashboardRealAmountTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardRealAmountTagOutput, err error)
		// GetSellerDashboardRealAmountCustomerTag 实际收入数据（客群+客户维度）
		GetSellerDashboardRealAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardRealAmountCustomerTagOutput, err error)
		// GetSellerDashboardCostAmountCustomer 经营成本数据（客户维度）
		GetSellerDashboardCostAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardCostAmountCustomerOutput, err error)
		// GetSellerDashboardCostAmountTag 经营成本数据（客群维度）
		GetSellerDashboardCostAmountTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardCostAmountTagOutput, err error)
		// GetSellerDashboardProfitAmountCustomer 经营毛利数据（客户维度）
		GetSellerDashboardProfitAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardProfitAmountCustomerOutput, err error)
		// GetSellerDashboardProfitAmountTag 经营毛利数据（客群维度）
		GetSellerDashboardProfitAmountTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardProfitAmountTagOutput, err error)
		// GetSellerDashboardSku 商品SKU视角
		GetSellerDashboardSku(ctx context.Context, in *model.SellerDashboardSkuInput) (out *model.SellerDashboardSkuOutput, err error)
		// GetSellerDashboardSpuGroup 商品SPU视角(纯按品类维度)
		GetSellerDashboardSpuGroup(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardSalesAmountSpuGroupOutput, err error)
		// GetSellerDashboardSpuGroupTag 商品SPU视角(纯客群+品类维度)
		GetSellerDashboardSpuGroupTag(ctx context.Context, in *model.SellerDashboardInput) (out *model.SellerDashboardSalesAmountSpuGroupTagOutput, err error)
		// ExportSalesAmountCustomer 导出经营流水数据（客户维度）
		ExportSalesAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportSalesAmountTag 导出经营流水数据（客群维度）
		ExportSalesAmountTag(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportSalesAmountCustomerTag 导出经营流水数据（客群+客户维度）
		ExportSalesAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportRealAmountCustomer 导出经营实收数据（客户维度）
		ExportRealAmountCustomer(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportRealAmountTag 导出经营实收数据（客群维度）
		ExportRealAmountTag(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportRealAmountCustomerTag 导出经营实收数据（客群+客户维度）
		ExportRealAmountCustomerTag(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportSku 导出经营数据 商品SKU视角
		ExportSku(ctx context.Context, in *model.SellerDashboardSkuInput) error
		// ExportTotalTag 导出整体经营数据（客群维度）
		ExportTotalTag(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportSpuGroup 导出商品SPU视角(纯按 品类维度)
		ExportSpuGroup(ctx context.Context, in *model.SellerDashboardInput) error
		// ExportSpuGroupTag 商品SPU视角(按 客群+品类维度)
		ExportSpuGroupTag(ctx context.Context, in *model.SellerDashboardInput) error
	}
	IAnalyticsUser interface {
		// 获取注册用户数量
		GetRegUser(ctx context.Context) *model.DashboardTopVo
		// 获取用户时间线
		GetUserTimeLine(ctx context.Context, input *model.TimelineInput) (out []*model.TimelineOutput, err error)
		// 获取用户数量
		GetUserNum(ctx context.Context, input *model.TimelineInput) (out *model.AnalyticsNumOutput, err error)
		GetTotalTradeUser(ctx context.Context, in *model.AnalyticsTotalTradeUserInput) (out model.AnalyticsTotalTradeUserOutput, err error)
		GetTotalTradeSeller(ctx context.Context, in *model.AnalyticsTotalTradeUserInput) (out model.AnalyticsTotalTradeUserOutput, err error)
		GetOrderTopUser(ctx context.Context, in *model.AnalyticsOrderTopUserInput) (out model.AnalyticsOrderTopUserOutput, err error)
		GetOrderTopBuyer(ctx context.Context, in *model.AnalyticsOrderTopUserInput) (out model.AnalyticsOrderTopUserOutput, err error)
	}
	IAnalyticsForBuyer interface {
		// StatOrderAmount 获取销售金额
		StatOrderAmount(ctx context.Context, in *model.BuyerAnalyticsInput) (float64, error)
		// GetOrderAmountGraph 获取销售金额时间线
		GetOrderAmountGraph(ctx context.Context, in *model.BuyerAnalyticsInput) (*model.OrderAmountTimeline, error)
		// GetPtPriceCmpList 商品价格对比
		GetPtPriceCmpList(ctx context.Context, in *model.BuyerPtPriceCmpInput) (*model.BuyerPtPriceCmpOutput, error)
	}

	IAnalyticsForSeller interface {
		// StatOrderState 订单状态统计
		StatOrderState(ctx context.Context, in *model.SellerOrderStateStatInput) (out *model.SellerOrderStateStat, err error)
	}
)

var (
	localAnalyticsUser      IAnalyticsUser
	localAnalyticsOrder     IAnalyticsOrder
	localAnalyticsProduct   IAnalyticsProduct
	localAnalyticsReturn    IAnalyticsReturn
	localAnalyticsSys       IAnalyticsSys
	localAnalyticsTrade     IAnalyticsTrade
	localAnalyticsForBuyer  IAnalyticsForBuyer
	localAnalyticsForSeller IAnalyticsForSeller
)

func AnalyticsForBuyer() IAnalyticsForBuyer {
	if localAnalyticsForBuyer == nil {
		panic("implement not found for interface IAnalyticsForBuyer, forgot register?")
	}
	return localAnalyticsForBuyer
}

func RegisterAnalyticsForBuyer(i IAnalyticsForBuyer) {
	localAnalyticsForBuyer = i
}

func AnalyticsTrade() IAnalyticsTrade {
	if localAnalyticsTrade == nil {
		panic("implement not found for interface IAnalyticsTrade, forgot register?")
	}
	return localAnalyticsTrade
}

func RegisterAnalyticsTrade(i IAnalyticsTrade) {
	localAnalyticsTrade = i
}

func AnalyticsUser() IAnalyticsUser {
	if localAnalyticsUser == nil {
		panic("implement not found for interface IAnalyticsUser, forgot register?")
	}
	return localAnalyticsUser
}

func RegisterAnalyticsUser(i IAnalyticsUser) {
	localAnalyticsUser = i
}

func AnalyticsOrder() IAnalyticsOrder {
	if localAnalyticsOrder == nil {
		panic("implement not found for interface IAnalyticsOrder, forgot register?")
	}
	return localAnalyticsOrder
}

func RegisterAnalyticsOrder(i IAnalyticsOrder) {
	localAnalyticsOrder = i
}

func AnalyticsProduct() IAnalyticsProduct {
	if localAnalyticsProduct == nil {
		panic("implement not found for interface IAnalyticsProduct, forgot register?")
	}
	return localAnalyticsProduct
}

func RegisterAnalyticsProduct(i IAnalyticsProduct) {
	localAnalyticsProduct = i
}

func AnalyticsReturn() IAnalyticsReturn {
	if localAnalyticsReturn == nil {
		panic("implement not found for interface IAnalyticsReturn, forgot register?")
	}
	return localAnalyticsReturn
}

func RegisterAnalyticsReturn(i IAnalyticsReturn) {
	localAnalyticsReturn = i
}

func AnalyticsSys() IAnalyticsSys {
	if localAnalyticsSys == nil {
		panic("implement not found for interface IAnalyticsSys, forgot register?")
	}
	return localAnalyticsSys
}

func RegisterAnalyticsSys(i IAnalyticsSys) {
	localAnalyticsSys = i
}

func AnalyticsForSeller() IAnalyticsForSeller {
	if localAnalyticsForSeller == nil {
		panic("implement not found for interface IAnalyticsForSeller, forgot register?")
	}
	return localAnalyticsForSeller
}

func RegisterAnalyticsForSeller(i IAnalyticsForSeller) {
	localAnalyticsForSeller = i
}
