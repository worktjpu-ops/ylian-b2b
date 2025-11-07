package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// SellerPurchaseReturnReq 采购订单列表
type SellerPurchaseReturnReq struct {
	g.Meta `path:"/stock/purchase/return" tags:"供应商的采购退单" method:"get" summary:"采购退单订单列表" auth:"res:SellePurchaseReturn:r"`
	model.PaginationInput
	model.TimeRange
	Search string `json:"search"`
}

type SellerPurchaseReturnRes model.PurchaseListOutput

// SellerAddPurchaseReturnReq 新增采购订单
type SellerAddPurchaseReturnReq struct {
	g.Meta       `path:"/stock/purchase/return/create" tags:"供应商的采购退单" method:"post" summary:"新增退单采购订单" auth:"res:SellePurchaseReturn:c"`
	SupplierId   int64                      `json:"supplier_id" v:"required|min:1#请选择供应商"` // 供应商编号
	WarehouseId  int64                      `json:"warehouse_id" v:"min:0#请选择仓库"`          // 仓库 id
	DeliveryTime *gtime.Time                `json:"delivery_time"`                         // 交货时间
	Remark       string                     `json:"remark"`
	Skus         []*model.PurchaseCreateSku `json:"skus"`
}

type SellerAddPurchaseReturnRes model.PurchaseCreateOutput

type SellerDetailPurchaseReturnReq struct {
	g.Meta  `path:"/stock/purchase/return/detail" tags:"供应商的采购退单" method:"get" summary:"采购退单订单详情" auth:"res:SellePurchaseReturn:r"`
	OrderId string `json:"order_id" v:"required#请选择订单 id"`
}

type SellerDetailPurchaseReturnRes model.PurchaseDetailOutput

// SellerAuditPurchaseReturnReq 订单审核
type SellerAuditPurchaseReturnReq struct {
	g.Meta  `path:"/stock/purchase/return/audit" tags:"供应商的采购退单" method:"post" summary:"审核退单采购订单" auth:"res:SellePurchaseReturn:u"`
	OrderId string `json:"order_id" v:"required#请选择订单 id"`
}

type SellerAuditPurchaseReturnRes struct{}

type SellerPurchaseReturnSignStockItem struct {
	ItemId   uint    `json:"item_id" v:"required|min:1#请选择商品" dc:"sku Id"`
	Quantity float64 `json:"quantity" v:"required|min:0.01#请输入商品数量|出库商品数量最小为 0.01" dc:"出库数量"`
	Remark   string  `json:"remark"      d:"" ` // 备注
}

// SellerPurchaseReturnSignStockReq 出库
type SellerPurchaseReturnSignStockReq struct {
	g.Meta      `path:"/stock/purchase/return/stock/sign" tags:"供应商的采购退单" method:"post" summary:"退单出库单" auth:"res:SellePurchaseReturn:u"`
	OrderId     string                               `json:"order_id" v:"required#请输入订单号" dc:"订单id"`
	WarehouseId int                                  `json:"warehouse_id" v:"required|min:1#请选择仓库" dc:"仓库 id"`
	Skus        []*SellerPurchaseReturnSignStockItem `json:"skus" v:"required#请选择商品" dc:"商品明细"`
}

type SellerPurchaseReturnSignStockRes struct {
	OrderId string `json:"order_id"`
	StockId string `json:"stock_id"`
}

// SellerPurchaseReturnRecordsReq 采购出入明细
type SellerPurchaseReturnRecordsReq struct {
	g.Meta `path:"/stock/purchase/return/records" tags:"供应商的采购退单" method:"get" summary:"采购退单出入明细列表" auth:"res:SellePurchaseReturn:r"`
	model.PaginationInput
	OrderId string `json:"order_id"`
}

type SellerPurchaseReturnRecordsRes model.PurchaseBillOutput

// SellerPurchaseReturnLogReq 采购订单操作日志
type SellerPurchaseReturnLogReq struct {
	g.Meta  `path:"/stock/purchase/return/operation_log" tags:"供应商的采购退单" method:"get" summary:"采购退单订单操作日志" auth:"res:SellePurchaseReturn:r"`
	OrderId string `json:"order_id" v:"required#请输入订单号" dc:"订单id"`
}

type SellerPurchaseReturnLogRes model.LogActionRelatedListOutput
