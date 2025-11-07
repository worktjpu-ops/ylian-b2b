package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 订单出库记录列表接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderStockListReq struct {
	g.Meta `path:"/trade/stock/out/list" tags:"库存" method:"get" summary:"出库记录列表接口" auth:"res:SellerOrder:r"`

	Search  string `json:"search"         v:"y_search"` // 搜索
	OrderId string `json:"order_id"       v:"required#请输入订单编号"   dc:"订单编号"`
}

type SellerOrderStockListRes []*model.OrderStockListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 订单出库记录列表接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderStockDetailReq struct {
	g.Meta `path:"/trade/stock/out/detail" tags:"库存" method:"get" summary:"出库记录列表接口" auth:"res:SellerOrder:r"`

	Search  string `json:"search"         v:"y_search"` // 搜索
	OrderId string `json:"order_id"       v:"required#请输入订单编号"   dc:"订单编号"`

	StockBillId      string `json:"stock_bill_id"          v:"required#请输入出库单编号"` // 购货(退货)单编号
	IsShowItemNumber bool   `json:"is_show_item_number"`                          // 是否展示商品编号，打印
	IsShowDelivery   bool   `json:"is_show_delivery"`                             // 是否展示配送地址, 打印
	IsShowBuyerStore bool   `json:"is_show_buyer_store"`                          // 是否展示买家店铺信息, 打印
}

type SellerOrderStockDetailRes *model.OrderStockListOutput
