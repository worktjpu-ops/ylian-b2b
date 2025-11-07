package analytics

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 采购额
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderAmountReq struct {
	g.Meta `path:"/analytics/order/amount" tags:"看数据" method:"get" summary:"采购额接口"  auth:"res:BuyerStat:r"`

	model.TimeRange
}

type BuyerOrderAmountRes struct {
	Amount float64 `json:"amount" dc:"采购额"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购额曲线图
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderAmountGraphReq struct {
	g.Meta `path:"/analytics/order/graph" tags:"看数据" method:"get" summary:"采购额曲线图接口"  auth:"res:BuyerStat:r"`

	model.TimeRange
}

type BuyerOrderAmountGraphRes model.OrderAmountTimeline

// ---------------------------------------------------------------------------------------------------------------------
// 商品价格对吧
// ---------------------------------------------------------------------------------------------------------------------

type BuyerPtPriceCmpReq struct {
	g.Meta `path:"/analytics/pt/price" tags:"看数据" method:"get" summary:"采购额列表接口"  auth:"res:BuyerStat:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"   dc:"排序条件" v:"required|in:asc,desc"`
	Sidx string `json:"sidx"  d:"range" dc:"排序字段" v:"required|in:range,amount,price"`

	model.TimeRange
}

type BuyerPtPriceCmpRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
