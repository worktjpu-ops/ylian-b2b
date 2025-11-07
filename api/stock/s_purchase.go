package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// SellerPurchaseReq 采购订单列表
type SellerPurchaseReq struct {
	g.Meta `path:"/stock/purchase" tags:"供应商的采购" method:"get" summary:"采购订单列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	model.TimeRange
	Search string `json:"search"`
}

type SellerPurchaseRes model.PurchaseListOutput

// SellerAddPurchaseReq 新增采购订单
type SellerAddPurchaseReq struct {
	g.Meta       `path:"/stock/purchase/create" tags:"供应商的采购" method:"post" summary:"新增采购订单" auth:"res:SellePurchase:c"`
	SupplierId   int64                      `json:"supplier_id" v:"required|min:1#请选择供应商"` // 供应商编号
	WarehouseId  int64                      `json:"warehouse_id" v:"min:0#请选择仓库"`          // 仓库 id
	DeliveryTime *gtime.Time                `json:"delivery_time"`                         // 交货时间
	Remark       string                     `json:"remark"`
	Skus         []*model.PurchaseCreateSku `json:"skus"`
}

type SellerAddPurchaseRes model.PurchaseCreateOutput

type SellerDetailPurchaseReq struct {
	g.Meta  `path:"/stock/purchase/detail" tags:"供应商的采购" method:"get" summary:"采购订单详情" auth:"res:SellePurchase:r"`
	OrderId string `json:"order_id" v:"required#请选择订单 id"`
}

type SellerDetailPurchaseRes model.PurchaseDetailOutput

// SellerAuditPurchaseReq 订单审核
type SellerAuditPurchaseReq struct {
	g.Meta  `path:"/stock/purchase/audit" tags:"供应商的采购" method:"post" summary:"审核采购订单" auth:"res:SellePurchase:u"`
	OrderId string `json:"order_id" v:"required#请选择订单 id"`
}

type SellerAuditPurchaseRes struct{}

type SellerPurchaseSignStockItem struct {
	ItemId   uint    `json:"item_id" v:"required|min:1#请选择商品" dc:"sku Id"`
	Quantity float64 `json:"quantity" v:"required|min:1#请输入商品单位" dc:"入库数量"`
	Remark   string  `json:"remark"      d:"" ` // 备注
}

// SellerPurchaseSignStockReq 入库
type SellerPurchaseSignStockReq struct {
	g.Meta      `path:"/stock/purchase/stock/sign" tags:"供应商的采购" method:"post" summary:"签收入库审核后的订单" auth:"res:SellePurchase:u"`
	OrderId     string                         `json:"order_id" v:"required#请输入订单号" dc:"订单id"`
	WarehouseId int                            `json:"warehouse_id" v:"required|min:1#请选择仓库" dc:"仓库 id"`
	Skus        []*SellerPurchaseSignStockItem `json:"skus" v:"required#请选择商品" dc:"商品明细"`
}

type SellerPurchaseSignStockRes struct {
	OrderId string `json:"order_id"`
	StockId string `json:"stock_id"`
}

// SellerPurchaseRecordsReq 采购出入明细
type SellerPurchaseRecordsReq struct {
	g.Meta `path:"/stock/purchase/records" tags:"供应商的采购" method:"get" summary:"采购出入明细列表" auth:"res:SellePurchase:r"`
	model.PaginationInput
	OrderId string `json:"order_id"`
}

type SellerPurchaseRecordsRes model.PurchaseBillOutput

// SellerPurchaseLogReq 采购订单操作日志
type SellerPurchaseLogReq struct {
	g.Meta  `path:"/stock/purchase/operation_log" tags:"供应商的采购" method:"get" summary:"采购订单操作日志" auth:"res:SellePurchase:r"`
	OrderId string `json:"order_id" v:"required#请输入订单号" dc:"订单id"`
}

type SellerPurchaseLogRes model.LogActionRelatedListOutput
