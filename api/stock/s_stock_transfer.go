package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// SellerStockTransferListReq 仓库出入明细
type SellerStockTransferListReq struct {
	g.Meta `path:"/stock/transfer/" tags:"库存转仓单" method:"get" summary:"转仓列表" auth:"res:SelleStock:r"`
	model.PaginationInput
	model.TimeRange
	State           int    `json:"state"` // 状态
	FromWarehouseId int64  `json:"from_warehouse_id"`
	ToWarehouseId   int64  `json:"to_warehouse_id"`
	Search          string `json:"search"      v:"y_search"` // 搜索
}

type SellerStockTransferListRes model.StockTransferListOutput

type SellerCreateStockTransferReq struct {
	g.Meta          `path:"/stock/transfer/" tags:"库存转仓单" method:"post" summary:"创建转仓" auth:"res:SelleStock:c"`
	FromWarehouseId int64                           `json:"from_warehouse_id" v:"required|min:1#请选择转出仓库"`
	ToWarehouseId   int64                           `json:"to_warehouse_id" v:"required|min:1#请选择转入仓库"`
	Remark          string                          `json:"remark"`
	Skus            []*model.StockTransferCreateSku `json:"skus" v:"required#请选择商品" dc:"商品明细"`
}

type SellerCreateStockTransferRes struct {
	BillId string `json:"bill_id"`
}

type SellerShowStockTransferReq struct {
	g.Meta `path:"/stock/transfer/{bill_id}" tags:"库存转仓单" method:"get" summary:"获取详情" auth:"res:SelleStock:r"`
	BillId string `json:"bill_id"`
}

type SellerShowStockTransferRes model.StockTransferDetailOutput

type SellerOverallAuditStockTransferReq struct {
	g.Meta `path:"/stock/transfer/{bill_id}/audit/overall" tags:"库存转仓单" method:"post" summary:"一键转仓" auth:"res:SelleStock:u"`
	BillId string `json:"bill_id"`
}

type SellerOverallAuditStockTransferRes struct {
}

type SellerOutAuditStockTransferReq struct {
	g.Meta `path:"/stock/transfer/{bill_id}/audit/out" tags:"库存转仓单" method:"post" summary:"审核出库" auth:"res:SelleStock:u"`
	BillId string `json:"bill_id"`
}

type SellerOutAuditStockTransferRes struct {
}

type SellerInAuditStockTransferReq struct {
	g.Meta `path:"/stock/transfer/{bill_id}/audit/in" tags:"库存转仓单" method:"post" summary:"审核入库" auth:"res:SelleStock:u"`
	BillId string `json:"bill_id"`
}

type SellerInAuditStockTransferRes struct {
}

type SellerTransferLogReq struct {
	g.Meta `path:"/stock/transfer/{bill_id}/operation_log" tags:"库存转仓单" method:"get" summary:"转单操作日志" auth:"res:SelleStock:r"`
	BillId string `json:"bill_id"`
}

type SellerTransferLogRes model.LogActionRelatedListOutput
