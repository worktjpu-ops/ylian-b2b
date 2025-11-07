package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// SellerStockBillReq 仓库出入明细
type SellerStockBillReq struct {
	g.Meta `path:"/stock/bill" tags:"库存" method:"get" summary:"库存出入库明细" auth:"res:SelleStock:r"`

	model.PaginationInput
	model.TimeRange

	BillTypeId  []int  `json:"bill_type_id"` // 入库还是出库
	Tag         string `json:"tag" v:"required|in:in,out"`
	Search      string `json:"search"      v:"y_search"` // 搜索
	WarehouseId int    `json:"warehouse_id" dc:"仓库 id"`
}

type SellerStockBillRes model.StockBillListOutput

type SellerStockBillItem struct {
	ProductId         uint    `json:"product_id" v:"required|min:1#请选择商品" dc:"spu Id"`
	ItemId            uint    `json:"item_id" v:"required|min:1#请选择商品" dc:"sku Id"`
	UnitId            int64   `json:"unit_id" v:"required|min:1#请输入商品单位" dc:"单位 id"`
	BillItemQuantity  float64 `json:"bill_item_quantity" v:"required|min:1#请输入商品单位" dc:"入库数量"`
	BillItemUnitPrice float64 `json:"bill_item_unit_price" dc:"单价"`
	BillItemRemark    string  `json:"bill_item_remark"` // 备注
}

// SellerAddStockBillReq 新增商品入库
type SellerAddStockBillReq struct {
	g.Meta          `path:"/stock/bill/create" tags:"库存" method:"post" summary:"新增入库" auth:"res:SelleStock:c"`
	WarehouseId     int                    `json:"warehouse_id" v:"required|min:1#请选择仓库" dc:"仓库 id"`
	StockBillDate   *gtime.Time            `json:"stock_bill_date" v:"required#请输入入库时间" dc:"入库时间"`
	BillType        string                 `json:"bill_type" v:"required|in:in,out#请选择类型" dc:"类型"`
	TransportTypeId int                    `json:"transport_type_id" v:"required|min:1#请输入入库时间" dc:"入库类型"`
	BillRemark      string                 `json:"bill_remark" dc:"订单备注"`
	EmployeeId      uint                   `json:"employee_id" dc:"经办人 id"`
	Skus            []*SellerStockBillItem `json:"skus" v:"required#请选择商品" dc:"商品明细"`
}

type SellerAddStockBillRes struct {
	StockId string `json:"stock_id"`
}

// SellerAuditStockBillReq 新增商品入库
type SellerAuditStockBillReq struct {
	g.Meta      `path:"/stock/bill/audit" tags:"库存" method:"post" summary:"审核进库" auth:"res:SelleStock:u"`
	StockBillId string `json:"stock_bill_id" v:"required|min:1#请选择入库单" dc:"入库号"`
}

type SellerAuditStockBillRes struct{}

// SellerDetailStockBillReq 新增商品入库
type SellerDetailStockBillReq struct {
	g.Meta      `path:"/stock/bill/detail" tags:"库存" method:"get" summary:"出入库单个详情" auth:"res:SelleStock:r"`
	StockBillId string `json:"stock_bill_id" v:"required|min:1#请选择入库单" dc:"单号"`
}

type SellerDetailStockBillRes model.StockBillDetailOutput

// SellerRemoveStockBillReq 删除
type SellerRemoveStockBillReq struct {
	g.Meta      `path:"/stock/bill/remove" tags:"库存" method:"post" summary:"删除记录" auth:"res:SelleStock:d"`
	StockBillId string `json:"stock_bill_id" v:"required|min:1#请选择入库单" dc:"单号"`
}

type SellerRemoveStockBillRes string

// SellersInvalidStockBillReq 作废
type SellersInvalidStockBillReq struct {
	g.Meta      `path:"/stock/bill/invalid" tags:"库存" method:"post" summary:"作废记录" auth:"res:SelleStock:d"`
	StockBillId string `json:"stock_bill_id" v:"required|min:1#请选择入库单" dc:"单号"`
}

type SellersInvalidStockBillRes string

// SellerStockBillLogReq 出入库单操作日志
type SellerStockBillLogReq struct {
	g.Meta  `path:"/stock/bill/operation_log" tags:"库存" method:"get" summary:"出入库单操作日志" auth:"res:SelleStock:r"`
	StockId string `json:"stock_id"`
}

type SellerStockBillLogRes model.LogActionRelatedListOutput
