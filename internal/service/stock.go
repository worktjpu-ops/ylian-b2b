package service

import (
	"context"
	"io"

	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IStock interface {
		List(ctx context.Context, in *model.StockListInput) (out *model.StockListOutput, err error)
		DownloadTpl(ctx context.Context, w io.Writer) error
		Import(ctx context.Context, in *model.SellerStockImportInput) (*model.SellerStockImportOutput, error)
		EditAlertQuantity(ctx context.Context, in *model.StockAlarmEditQuantityInput) (out *model.StockAlarmEditQuantityOutput, err error)
		AlarmList(ctx context.Context, in *model.StockAlarmListInput) (out *model.StockAlarmListOutput, err error)
	}
	IStocktaking interface {
		List(ctx context.Context, in *model.StocktakingListInput) (out *model.StocktakingListOutput, err error)
		Detail(ctx context.Context, in *model.StocktakingDetailInput) (out *model.StocktakingDetailOutput, err error)
		Add(ctx context.Context, in *model.StocktakingAddInput) (out *model.StocktakingAddOutput, err error)
		Audit(ctx context.Context, in *model.StocktakingAuditInput) (out *model.StocktakingAuditOutput, err error)
		Base(ctx context.Context, in *model.StocktakingBaseInput) (out *model.StocktakingBaseOutput, err error)
		Export(ctx context.Context, w io.Writer, in *model.StocktakingExportInput) error
		Import(ctx context.Context, in *model.StocktakingImportInput) (*model.StocktakingImportOutput, error)
		DownloadTplEmpty(ctx context.Context, w io.Writer) error
		DownloadTplWarehouse(ctx context.Context, w io.Writer, warehouseId int) error
		DownloadTplProduct(ctx context.Context, w io.Writer, in *model.StocktakingTplProductInput) error
		GetStatusName(status uint) string
	}
	IStockBill interface {
		// Detail 查询数据
		Detail(ctx context.Context, in *model.StockBillDetailInput) (out *model.StockBillDetailOutput, err error)
		// List 分页读取
		List(ctx context.Context, in *model.StockBillListInput) (out *model.StockBillListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *model.StockAddBillInput) (stockId string, err error)
		MakeAsState(ctx context.Context, in *model.StockBillMakeAsInput) (stockId string, err error)
		AuditBill(ctx context.Context, in *model.StockAuditBillInput) error
		// GetSkuBillItemMp 读取订单发货记录
		GetSkuBillItemMp(ctx context.Context, orderItemIds []uint64) (map[uint64][]*entity.StockBillItem, error)
		// GetOrderStockList 分页读取
		GetOrderStockList(ctx context.Context, in *model.OrderStockListInput) (out []*model.OrderStockListOutput, err error)
		// GetOrderStockDetail 分页读取
		GetOrderStockDetail(ctx context.Context, in *model.OrderStockListInput) (out *model.OrderStockListOutput, err error)
	}
	IStockTransfer interface {
		List(ctx context.Context, in *model.StockTransferListInput) (out *model.StockTransferListOutput, err error)
		Detail(ctx context.Context, in *model.StockTransferDetailInput) (out *model.StockTransferDetailOutput, err error)
		Create(ctx context.Context, in *model.StockTransferCreateBillInput) (billOrderId string, err error)
		OverallAudit(ctx context.Context, in *model.StockTransferOverallAuditInput) (err error)
	}
	IWarehouse interface {
		GetWarehouseList(ctx context.Context, in *model.WarehouseBaseListInput) (out *model.WarehouseBaseListOutput, err error)
		AddWarehouse(ctx context.Context, in *model.WarehouseCreateInput) (warehouseId int64, err error)
		EditWarehouse(ctx context.Context, in *model.WarehouseEditInput) (err error)
		GetWarehouseById(ctx context.Context, Id uint) (out *model.WarehouseBaseListVo, err error)
		EditWarehouseEnable(ctx context.Context, in *model.WarehouseEditEnableInput) (err error)
		EditStorageLocation(ctx context.Context, in *model.WarehouseEditStorageLocationInput) (err error)
	}
	IWarehouseItem interface {
		// Get 读取订单
		Get(ctx context.Context, id any) (out *entity.WarehouseItem, err error)
		// Gets 读取多条订单
		Gets(ctx context.Context, id any) (list []*entity.WarehouseItem, err error)
		// Find 查询数据
		Find(ctx context.Context, in *model.WarehouseItemListInput) (out []*entity.WarehouseItem, err error)
		// List 分页读取
		List(ctx context.Context, in *model.WarehouseItemListInput) (out *model.WarehouseItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.WarehouseItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.WarehouseItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// GetSkuWarehouseItemMp 获取订单商品对应的仓库商品
		GetSkuWarehouseItemMp(ctx context.Context, itemIds []uint64) (map[uint64][]*entity.WarehouseItem, error)
	}
	ISupplier interface {
		GetSupplierList(ctx context.Context, in *model.SupplierListInput) (out *model.SupplierListOutput, err error)
		AddSupplier(ctx context.Context, in *model.SupplierCreateInput) (supplierId uint, err error)
		EditSupplier(ctx context.Context, in *model.SupplierEditInput) (err error)
		GetSupplierBySupplierId(ctx context.Context, supplierId uint) (out *model.SupplierListVo, err error)
	}
	IPurchase interface {
		List(ctx context.Context, in *model.PurchaseListInput) (out *model.PurchaseListOutput, err error)
		Create(ctx context.Context, in *model.PurchaseCreateInput) (out *model.PurchaseCreateOutput, err error)
		Detail(ctx context.Context, in *model.PurchaseDetailInput) (out *model.PurchaseDetailOutput, err error)
		Audit(ctx context.Context, in *model.PurchaseAuditInput) error
		BillRecords(ctx context.Context, in *model.PurchaseBillInput) (out *model.PurchaseBillOutput, err error)
		SignToStock(ctx context.Context, in *model.PurchaseSignStockInput) (out *model.PurchaseSignStockOutput, err error)
		StatLastProductList(ctx context.Context, in *model.PurchaseStatLastProductListInput) (out *model.PurchaseStatLastProductListOutput, err error)
		StatOrderProductSummary(ctx context.Context, in *model.PurchaseStatOrderProductSummaryInput) (out *model.PurchaseStatOrderProductSummaryOutput, err error)
		StatOrderProductList(ctx context.Context, in *model.PurchaseStatOrderProductListInput) (out *model.PurchaseStatOrderProductListOutput, err error)
		StatOrderSupplierSummary(ctx context.Context, in *model.PurchaseStatOrderSupplierSummaryInput) (out *model.PurchaseStatOrderSupplierSummaryOutput, err error)
		StatOrderSupplierList(ctx context.Context, in *model.PurchaseStatOrderSupplierListInput) (out *model.PurchaseStatOrderSupplierListOutput, err error)
		StatStockProductSummary(ctx context.Context, in *model.PurchaseStatStockProductSummaryInput) (out *model.PurchaseStatStockProductSummaryOutput, err error)
		StatStockProductList(ctx context.Context, in *model.PurchaseStatStockProductListInput) (out *model.PurchaseStatStockProductListOutput, err error)
		StatStockSupplierSummary(ctx context.Context, in *model.PurchaseStatStockSupplierSummaryInput) (out *model.PurchaseStatStockSupplierSummaryOutput, err error)
		StatStockSupplierList(ctx context.Context, in *model.PurchaseStatStockSupplierListInput) (out *model.PurchaseStatStockSupplierListOutput, err error)
	}
	IPurchasePayment interface {
		List(ctx context.Context, in *model.PurchaseListPaymentInput) (out model.PurchaseListPaymentOutput, err error)
		Stat(ctx context.Context, in *model.PurchaseStatPaymentInput) (out *model.PurchaseStatPaymentOutput, err error)
		Create(ctx context.Context, in *model.PurchaseCreatePaymentInput) (out *model.PurchaseCreatePaymentOutput, err error)
		MarkAsDisable(ctx context.Context, in *model.PurchasePaymentMakeAsInput) error
	}
)

var (
	localStock           IStock
	localStockBill       IStockBill
	localStockTransfer   IStockTransfer
	localWarehouse       IWarehouse
	localWarehouseItem   IWarehouseItem
	localSupplier        ISupplier
	localPurchase        IPurchase
	localPurchasePayment IPurchasePayment
	localStocktaking     IStocktaking
)

func Stock() IStock {
	if localStock == nil {
		panic("implement not found for interface IStock, forgot register?")
	}
	return localStock
}

func RegisterStock(i IStock) {
	localStock = i
}

func Stocktaking() IStocktaking {
	if localStocktaking == nil {
		panic("implement not found for interface IStocktaking, forgot register?")
	}
	return localStocktaking
}

func RegisterStocktaking(i IStocktaking) {
	localStocktaking = i
}

func StockBill() IStockBill {
	if localStockBill == nil {
		panic("implement not found for interface IStockBill, forgot register?")
	}
	return localStockBill
}

func RegisterStockBill(i IStockBill) {
	localStockBill = i
}

func StockTransfer() IStockTransfer {
	if localStockTransfer == nil {
		panic("implement not found for interface IStockTransfer, forgot register?")
	}
	return localStockTransfer
}

func RegisterStockTransfer(i IStockTransfer) {
	localStockTransfer = i
}

func Warehouse() IWarehouse {
	if localWarehouse == nil {
		panic("implement not found for interface IWarehouse, forgot register?")
	}
	return localWarehouse
}

func RegisterWarehouse(i IWarehouse) {
	localWarehouse = i
}

func WarehouseItem() IWarehouseItem {
	if localWarehouseItem == nil {
		panic("implement not found for interface IWarehouseItem, forgot register?")
	}
	return localWarehouseItem
}

func RegisterWarehouseItem(i IWarehouseItem) {
	localWarehouseItem = i
}

func Supplier() ISupplier {
	if localSupplier == nil {
		panic("implement not found for interface ISupplier, forgot register?")
	}
	return localSupplier
}

func RegisterSupplier(i ISupplier) {
	localSupplier = i
}

func Purchase() IPurchase {
	if localPurchase == nil {
		panic("implement not found for interface IPurchase, forgot register?")
	}
	return localPurchase
}

func RegisterPurchase(i IPurchase) {
	localPurchase = i
}

func PurchasePayment() IPurchasePayment {
	if localPurchasePayment == nil {
		panic("implement not found for interface IPurchasePayment, forgot register?")
	}
	return localPurchasePayment
}

func RegisterPurchasePayment(i IPurchasePayment) {
	localPurchasePayment = i
}
