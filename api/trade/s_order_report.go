package trade

import "github.com/gogf/gf/v2/frame/g"

// ---------------------------------------------------------------------------------------------------------------------
// 订单列表导出
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderListExportReq struct {
	g.Meta `path:"/trade/order/export" tags:"交易订单" method:"get" summary:"订单列表导出接口" auth:"res:SellerOrder:r"`

	OrderQueryParams
}
type SellerOrderListExportRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 订单商品详情导出
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderDetailExportReq struct {
	g.Meta `path:"/trade/order/sku/export" tags:"交易订单" method:"get" summary:"订单商品详情导出接口" auth:"res:SellerOrder:r"`

	OrderQueryParams
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单商品出库导出
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderPickExportReq struct {
	g.Meta `path:"/trade/order/pick/export" tags:"交易订单" method:"get" summary:"订单商品出库导出接口" auth:"res:SellerOrder:r"`

	OrderQueryParams
}
