package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/utility/core/ml"
)

type BuyerOrderInvoiceListReq struct {
	g.Meta `path:"/trade/orderInvoice/list" tags:"发票管理" method:"get" summary:"发票管理列表接口" auth:"res:BuyerInvoice:r"`
	ml.BaseList

	UserId        uint `json:"user_id"                   `        // 用户编号
	InvoiceStatus uint `json:"invoice_status"                   ` // 状态

	OrderId      string `json:"order_id"   where:"LIKE"       ` // 订单编号
	InvoiceTitle string `json:"invoice_title"  where:"LIKE"   ` // 发票抬头
}

type BuyerOrderInvoiceListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type BuyerOrderInvoiceAddReq struct {
	g.Meta `path:"/trade/orderInvoice/add" tags:"发票管理" method:"post" summary:"发票管理编辑接口" auth:"res:BuyerInvoice:c"`

	SellerOrderInvoiceAdd
}

type BuyerOrderInvoiceAddRes struct {
	OrderInvoiceId uint `json:"order_invoice_id" dc:"发票管理编号"   ` // 发票管理编号
}

type BuyerOrderInvoiceEditReq struct {
	g.Meta `path:"/trade/orderInvoice/edit" tags:"发票管理" method:"post" summary:"发票管理编辑接口" auth:"res:BuyerInvoice:u"`

	OrderInvoiceId uint `json:"order_invoice_id"  dc:"发票管理编号"   ` // 发票管理编号
	SellerOrderInvoiceAdd
}

type BuyerOrderInvoiceEditRes struct {
	OrderInvoiceId uint `json:"order_invoice_id" dc:"发票管理编号"   ` // 发票管理编号
}
