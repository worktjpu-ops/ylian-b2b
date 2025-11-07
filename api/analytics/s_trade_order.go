package analytics

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// SellerOrderWaitShippingCountReq 交易用户时间统计
type SellerOrderWaitShippingCountReq struct {
	g.Meta `path:"/analytics/order/wait_shipping/count" tags:"看数据" method:"get" summary:"订单待发货时间分布" auth:"res:SellerStat:r"`
}

type SellerOrderWaitShippingCountRes []model.AnalyticsCountItem

// SellerOrderWaitShippingReq 订单待发货
type SellerOrderWaitShippingReq struct {
	g.Meta `path:"/analytics/order/wait_shipping" tags:"看数据" method:"get" summary:"订单待发货" auth:"res:SellerStat:r"`
	model.TimeRange
	model.PaginationInput
}

type SellerOrderWaitShippingRes *model.AnalyticsSellerOrderWaitShippingOutput

type SellerOrderReceivableCountReq struct {
	g.Meta `path:"/analytics/order/receivable/time/count" tags:"看数据" method:"get" summary:"应收账款按时间分布" auth:"res:SellerStat:r"`
}

type SellerOrderReceivableCountRes model.AnalyticsSellerOrderReceivableCountOutput

type SellerOrderReceivableReq struct {
	g.Meta `path:"/analytics/order/receivable/time" tags:"看数据" method:"get" summary:"应收账款" auth:"res:SellerStat:r"`
	model.TimeRange
	model.PaginationInput
}

type SellerOrderReceivableRes model.AnalyticsSellerOrderReceivableOutput

type SellerOrderReceivableAmountCountReq struct {
	g.Meta `path:"/analytics/order/receivable/amount/count" tags:"看数据" method:"get" summary:"应收账款按金额分布" auth:"res:SellerStat:r"`
}

type SellerOrderReceivableAmountCountRes model.AnalyticsSellerOrderReceivableAmountCountOutput

type SellerOrderReceivableAmountReq struct {
	g.Meta      `path:"/analytics/order/receivable/amount" tags:"看数据" method:"get" summary:"应收账款按金额" auth:"res:SellerStat:r"`
	StartAmount float64 `json:"start_amount" dc:"开始金额"`
	EndAmount   float64 `json:"end_amount" dc:"结束金额"`
	model.PaginationInput
}

type SellerOrderReceivableAmountRes model.AnalyticsSellerOrderReceivableAmountOutput

type SellerOrderReceivableBuyerCountReq struct {
	g.Meta `path:"/analytics/order/receivable/buyer/count" tags:"看数据" method:"get" summary:"应收账款按买方分布" auth:"res:SellerStat:r"`
}

type SellerOrderReceivableBuyerCountRes model.AnalyticsSellerOrderReceivableBuyerCountOutput

type SellerOrderReceivableBuyerReq struct {
	g.Meta `path:"/analytics/order/receivable/buyer" tags:"看数据" method:"get" summary:"应收账款按买方" auth:"res:SellerStat:r"`
	model.PaginationInput
	BuyerStoreId uint `json:"buyer_store_id"`
}

type SellerOrderReceivableBuyerRes model.AnalyticsSellerOrderReceivableBuyerOutput

type SellerOrderTrendReq struct {
	g.Meta `path:"/analytics/order/trend" tags:"看数据" method:"get" summary:"订单趋势" auth:"res:SellerStat:r"`
	model.TimeRange
}

type SellerOrderTrendRes model.AnalyticsSellerOrderTrendOutput

type SellerOrderStatReq struct {
	g.Meta `path:"/analytics/order/stat" tags:"看数据" method:"get" summary:"统计数据" auth:"res:SellerStat:r"`
	model.TimeRange
}

type SellerOrderStatRes model.AnalyticsSellerOrderStatOutput

type SellerOrderDashboardReq struct {
	g.Meta `path:"/analytics/order/dashboard" tags:"看数据" method:"get" summary:"统计数据" auth:"res:SellerStat:r"`
	model.TimeRange
}

type SellerOrderDashboardRes model.AnalyticsSellerOrderDashboardOutput

type DashboardReq struct {
	model.TimeRange
	TimeRangeType  string   `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
	CustomerTagIds []uint64 `json:"customer_tag_ids"                 `                                                //客群标签
	Search         string   `json:"search"         v:"y_search"`                                                      //客户信息搜索(支持客户名字、客户编码、客户联系人、联系电话)
	SalesmanIds    []uint   `json:"salesman_ids"                    `                                                 //业务员
	GroupId        []uint   `json:"group_id"  `                                                                       //商品分组
	ProductTagId   []uint   `json:"product_tag_id"`                                                                   //商品标签
}

type SellerDashboardTotalCustomerReq struct {
	g.Meta `path:"/analytics/order/dashboard/total/customer" tags:"数据看板" method:"get" summary:"数据看板:整体经营数据-按照客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardTotalCustomerRes model.SellerDashboardTotalCustomerOutput

type SellerDashboardTotalCustomerTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/total/customerTag" tags:"数据看板" method:"get" summary:"数据看板:整体经营数据-按照客群+客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardTotalCustomerTagRes model.SellerDashboardTotalCustomerTagOutput

type SellerDashboardTotalTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/total/tag" tags:"数据看板" method:"get" summary:"数据看板:整体经营数据-按照客群维度" auth:"res:SellerStat:r"`
	model.TimeRange
	DashboardReq
}

type SellerDashboardTotalTagRes model.SellerDashboardTotalTagOutput

type SellerDashboardSalesAmountCustomerReq struct {
	g.Meta `path:"/analytics/order/dashboard/salesAmount/customer" tags:"数据看板" method:"get" summary:"数据看板:经营流水数据-按照客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardSalesAmountCustomerRes model.SellerDashboardSalesAmountCustomerOutput

type SellerDashboardSalesAmountCustomerTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/salesAmount/customerTag" tags:"数据看板" method:"get" summary:"数据看板:经营流水数据-按照客群+客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardSalesAmountCustomerTagRes model.SellerDashboardSalesAmountCustomerTagOutput

type SellerDashboardSalesAmountTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/salesAmount/tag" tags:"数据看板" method:"get" summary:"数据看板:经营流水数据-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardSalesAmountTagRes model.SellerDashboardSalesAmountTagOutput

type SellerDashboardCostAmountCustomerReq struct {
	DashboardReq
}

type SellerDashboardCostAmountCustomerRes model.SellerDashboardCostAmountCustomerOutput

//type SellerDashboardCostAmountCustomerTagReq struct {
//	g.Meta `path:"/analytics/order/dashboard/costAmount/customerTag" tags:"数据看板" method:"get" summary:"数据看板:经营成本数据-按照客群+客户维度" auth:"res:SellerStat:r"`
//	model.TimeRange
//	TimeRangeType  string   `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
//	CustomerTagIds []uint64 `json:"customer_tag_ids"                 `                                                //客群标签
//	Search         string   `json:"search"         v:"y_search"`                                                      //客户信息搜索(支持客户名字、客户编码、客户联系人、联系电话)
//	SalesmanIds    []uint   `json:"salesman_ids"                    `                                                 //业务员
//}
//
//type SellerDashboardCostAmountCustomerTagRes model.SellerDashboardCostAmountCustomerTagOutput

type SellerDashboardCostAmountTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/costAmount/tag" tags:"数据看板" method:"get" summary:"数据看板:经营成本数据-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardCostAmountTagRes model.SellerDashboardCostAmountTagOutput

type SellerDashboardProfitAmountCustomerReq struct {
	g.Meta `path:"/analytics/order/dashboard/profitAmount/customer" tags:"数据看板" method:"get" summary:"数据看板:经营毛利数据-按照客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardProfitAmountCustomerRes model.SellerDashboardProfitAmountCustomerOutput

//type SellerDashboardProfitAmountCustomerTagReq struct {
//	g.Meta `path:"/analytics/order/dashboard/profitAmount/customerTag" tags:"数据看板" method:"get" summary:"数据看板:经营毛利数据-按照客群+客户维度" auth:"res:SellerStat:r"`
//	model.TimeRange
//	TimeRangeType  string   `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
//	CustomerTagIds []uint64 `json:"customer_tag_ids"                 `                                                //客群标签
//	Search         string   `json:"search"         v:"y_search"`                                                      //客户信息搜索(支持客户名字、客户编码、客户联系人、联系电话)
//	SalesmanIds    []uint   `json:"salesman_ids"                    `                                                 //业务员
//}
//
//type SellerDashboardProfitAmountCustomerTagRes model.SellerDashboardProfitAmountCustomerTagOutput

type SellerDashboardProfitAmountTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/profitAmount/tag" tags:"数据看板" method:"get" summary:"数据看板:经营毛利数据-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardProfitAmountTagRes model.SellerDashboardProfitAmountTagOutput

type SellerDashboardRealAmountCustomerReq struct {
	g.Meta `path:"/analytics/order/dashboard/realAmount/customer" tags:"数据看板" method:"get" summary:"数据看板:实际收入数据-按照客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardRealAmountCustomerRes model.SellerDashboardRealAmountCustomerOutput

type SellerDashboardRealAmountCustomerTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/realAmount/customerTag" tags:"数据看板" method:"get" summary:"数据看板:实际收入数据-按照客群+客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardRealAmountCustomerTagRes model.SellerDashboardRealAmountCustomerTagOutput

type SellerDashboardRealAmountTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/realAmount/tag" tags:"数据看板" method:"get" summary:"数据看板:实际收入数据-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type SellerDashboardRealAmountTagRes model.SellerDashboardRealAmountTagOutput

type SellerDashboardSpuGroupReq struct {
	g.Meta `path:"/analytics/order/dashboard/spu/group" tags:"数据看板" method:"get" summary:"数据看板:商品SPU视角-纯按照品类维度" auth:"res:SellerStat:r"`
	model.TimeRange
	TimeRangeType  string   `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
	CustomerTagIds []uint64 `json:"customer_tag_ids"                 `                                                //客群标签
}

type SellerDashboardSpuGroupRes model.SellerDashboardSalesAmountSpuGroupOutput

type SellerDashboardSpuGroupTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/spu/groupTag" tags:"数据看板" method:"get" summary:"数据看板:商品SPU视角-按客群＋品类维度" auth:"res:SellerStat:r"`
	model.TimeRange
	TimeRangeType string `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
}

type SellerDashboardSpuGroupTagRes model.SellerDashboardSalesAmountSpuGroupTagOutput

type SellerDashboardSkuReq struct {
	g.Meta `path:"/analytics/order/dashboard/sku" tags:"数据看板" method:"get" summary:"数据看板:商品SKU视角" auth:"res:SellerStat:r"`
	model.TimeRange
	TimeRangeType string `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
	model.PaginationInput
}

type SellerDashboardSkuRes model.SellerDashboardSkuOutput

type ExportSalesAmountCustomerReq struct {
	g.Meta `path:"/analytics/order/dashboard/salesAmount/customer/export" tags:"数据看板" method:"get" summary:"报表导出:经营流水数据-按照客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportSalesAmountCustomerRes model.ExportSalesAmountCustomerOutput

type ExportSalesAmountTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/salesAmount/tag/export" tags:"数据看板" method:"get" summary:"报表导出:经营流水数据-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportSalesAmountTagRes model.ExportSalesAmountTagOutput

type ExportSalesAmountCustomerTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/salesAmount/customerTag/export" tags:"数据看板" method:"get" summary:"报表导出:经营流水数据-按照客群+客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportSalesAmountCustomerTagRes model.ExportSalesAmountCustomerTagOutput

type ExportRealAmountCustomerReq struct {
	g.Meta `path:"/analytics/order/dashboard/realAmount/customer/export" tags:"数据看板" method:"get" summary:"报表导出:经营实收数据-按照客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportRealAmountCustomerRes model.ExportRealAmountCustomerOutput

type ExportRealAmountTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/realAmount/tag/export" tags:"数据看板" method:"get" summary:"报表导出:经营实收数据-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportRealAmountTagRes model.ExportRealAmountTagOutput

type ExportRealAmountCustomerTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/realAmount/customerTag/export" tags:"数据看板" method:"get" summary:"报表导出:经营实收水数据-按照客群+客户维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportRealAmountCustomerTagRes model.ExportRealAmountCustomerTagOutput

type ExportSkuReq struct {
	g.Meta `path:"/analytics/order/dashboard/sku/export" tags:"数据看板" method:"get" summary:"报表导出:商品SKU视角" auth:"res:SellerStat:r"`
	model.TimeRange
	TimeRangeType string `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
	model.PaginationInput
}

type ExportSkuRes model.ExportSkuOutput

type ExportTotalTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/total/tag/export" tags:"数据看板" method:"get" summary:"报表导出:整体经营-按照客群维度" auth:"res:SellerStat:r"`
	DashboardReq
}

type ExportTotalTagRes model.ExportTotalTagOutput

type ExportSpuGroupReq struct {
	g.Meta `path:"/analytics/order/dashboard/spu/group/export" tags:"数据看板" method:"get" summary:"报表导出:整体经营-按照客群维度" auth:"res:SellerStat:r"`
	model.TimeRange
	TimeRangeType  string   `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
	CustomerTagIds []uint64 `json:"customer_tag_ids"                 `                                                //客群标签
}

type ExportSpuGroupRes model.ExportSpuGroupOutput

type ExportSpuGroupTagReq struct {
	g.Meta `path:"/analytics/order/dashboard/spu/groupTag/export" tags:"数据看板" method:"get" summary:"报表导出:整体经营-按照客群维度" auth:"res:SellerStat:r"`
	model.TimeRange
	TimeRangeType  string   `json:"time_range_type" v:"required|in:day,week,month,year,range#请输入统计时间周期类型" d:"month" ` //day,week,month,year,range
	CustomerTagIds []uint64 `json:"customer_tag_ids"                 `                                                //客群标签
}

type ExportSpuGroupTagRes model.ExportSpuGroupTagOutput
