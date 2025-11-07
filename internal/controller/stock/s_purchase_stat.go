package stock

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

func (c *cSellerPurchase) StatOrderProductSummary(ctx context.Context, req *stock.SellerPurchaseStatOrderProductSummaryReq) (res *stock.SellerPurchaseStatOrderProductSummaryRes, err error) {
	in := &model.PurchaseStatOrderProductSummaryInput{
		Where: do.SupplierOrderItem{StoreId: service.BizCtx().GetStoreId(ctx)},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrderItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	summary, err := service.Purchase().StatOrderProductSummary(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatOrderProductSummaryRes)(summary), nil
}

func (c *cSellerPurchase) StatOrderProductList(ctx context.Context, req *stock.SellerPurchaseStatOrderProductListReq) (res *stock.SellerPurchaseStatOrderProductListRes, err error) {
	in := &model.PurchaseStatOrderProductListInput{
		BaseList: ml.BaseList{Sidx: dao.SupplierOrderItem.Columns().ItemId, Sort: "asc"},
		Where:    do.SupplierOrderItem{StoreId: service.BizCtx().GetStoreId(ctx)},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrderItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	out, err := service.Purchase().StatOrderProductList(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatOrderProductListRes)(out), nil
}

func (c *cSellerPurchase) StatLastProductList(ctx context.Context, req *stock.SellerPurchaseStatLastProductListReq) (res *stock.SellerPurchaseStatLastProductListRes, err error) {
	in := &model.PurchaseStatLastProductListInput{
		BaseList:  ml.BaseList{},
		Where:     do.SupplierOrderItem{StoreId: service.BizCtx().GetStoreId(ctx)},
		LastPrice: 3,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrderItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	out, err := service.Purchase().StatLastProductList(ctx, in)
	if err != nil {
		return nil, err
	}

	return (*stock.SellerPurchaseStatLastProductListRes)(out), err
}

func (c *cSellerPurchase) StatOrderSupplierSummary(ctx context.Context, req *stock.SellerPurchaseStatOrderSupplierSummaryReq) (res *stock.SellerPurchaseStatOrderSupplierSummaryRes, err error) {
	in := &model.PurchaseStatOrderSupplierSummaryInput{
		Where: do.SupplierOrderItem{StoreId: service.BizCtx().GetStoreId(ctx)},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrderItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	summary, err := service.Purchase().StatOrderSupplierSummary(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatOrderSupplierSummaryRes)(summary), nil
}

func (c *cSellerPurchase) StatOrderSupplierList(ctx context.Context, req *stock.SellerPurchaseStatOrderSupplierListReq) (res *stock.SellerPurchaseStatOrderSupplierListRes, err error) {
	in := &model.PurchaseStatOrderSupplierListInput{
		BaseList: ml.BaseList{Sidx: dao.SupplierOrderItem.Columns().SupplierId, Sort: "desc"},
		Where:    do.SupplierOrderItem{StoreId: service.BizCtx().GetStoreId(ctx)},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	err = ml.ConvertReqToInputWhere(req, &in.Where, &in.WhereExt)
	if err != nil {
		return nil, err
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrderItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	out, err := service.Purchase().StatOrderSupplierList(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatOrderSupplierListRes)(out), nil
}

func (c *cSellerPurchase) StatStockProductSummary(ctx context.Context, req *stock.SellerPurchaseStatProductSummaryReq) (res *stock.SellerPurchaseStatProductSummaryRes, err error) {
	in := &model.PurchaseStatStockProductSummaryInput{
		Where: do.StockBill{StoreId: service.BizCtx().GetStoreId(ctx), BillTypeId: consts.BillTypePo},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.TimeRange.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.StartTime,
			Symbol: ml.GE,
		})
	}
	if req.TimeRange.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.EndTime,
			Symbol: ml.LE,
		})
	}
	if req.SupplierId > 0 {
		in.Where.SupplierId = req.SupplierId
	}
	if req.TransportTypeId > 0 {
		in.Where.TransportTypeId = req.TransportTypeId
	}
	if req.StockIdSearch != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().StockBillId,
			Val:    req.StockIdSearch,
			Symbol: ml.LIKE,
		})
	}
	if req.Search != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().OrderId,
			Val:    req.Search,
			Symbol: ml.LIKE,
		})
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	if req.WarehouseId > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().WarehouseId,
			Val:    req.WarehouseId,
			Symbol: ml.EQ,
		})
	}
	summary, err := service.Purchase().StatStockProductSummary(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatProductSummaryRes)(summary), nil
}

func (c *cSellerPurchase) StatStockProductList(ctx context.Context, req *stock.SellerPurchaseStatProductListReq) (res *stock.SellerPurchaseStatProductListRes, err error) {
	in := &model.PurchaseStatStockProductListInput{
		BaseList: ml.BaseList{Sidx: dao.StockBillItem.Columns().ItemId, Sort: "asc"},
		Where:    do.StockBillItem{StoreId: service.BizCtx().GetStoreId(ctx), BillTypeId: consts.BillTypePo},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.TimeRange.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.StartTime,
			Symbol: ml.GT,
		})
	}
	if req.TimeRange.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.EndTime,
			Symbol: ml.LE,
		})
	}
	if req.SupplierId > 0 {
		in.Where.SupplierId = req.SupplierId
	}
	if req.TransportTypeId > 0 {
		in.Where.TransportTypeId = req.TransportTypeId
	}
	if req.StockIdSearch != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().StockBillId,
			Val:    "%" + req.StockIdSearch + "%",
			Symbol: ml.LIKE,
		})
	}
	if req.Search != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().OrderId,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	if req.WarehouseId > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().WarehouseId,
			Val:    req.WarehouseId,
			Symbol: ml.EQ,
		})
	}
	out, err := service.Purchase().StatStockProductList(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatProductListRes)(out), nil
}

func (c *cSellerPurchase) StatStockSupplierSummary(ctx context.Context, req *stock.SellerPurchaseStatSupplierSummaryReq) (res *stock.SellerPurchaseStatSupplierSummaryRes, err error) {
	in := &model.PurchaseStatStockSupplierSummaryInput{
		Where: do.StockBill{StoreId: service.BizCtx().GetStoreId(ctx), BillTypeId: consts.BillTypePo},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.TimeRange.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.StartTime,
			Symbol: ml.GT,
		})
	}
	if req.TimeRange.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.EndTime,
			Symbol: ml.LE,
		})
	}
	if req.SupplierId > 0 {
		in.Where.SupplierId = req.SupplierId
	}
	if req.TransportTypeId > 0 {
		in.Where.TransportTypeId = req.TransportTypeId
	}
	if req.StockIdSearch != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().StockBillId,
			Val:    req.StockIdSearch,
			Symbol: ml.LIKE,
		})
	}
	if req.Search != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().OrderId,
			Val:    req.Search,
			Symbol: ml.LIKE,
		})
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	if req.WarehouseId > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().WarehouseId,
			Val:    req.WarehouseId,
			Symbol: ml.EQ,
		})
	}
	summary, err := service.Purchase().StatStockSupplierSummary(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatSupplierSummaryRes)(summary), nil
}

func (c *cSellerPurchase) StatStockSupplierList(ctx context.Context, req *stock.SellerPurchaseStatSupplierListReq) (res *stock.SellerPurchaseStatSupplierListRes, err error) {
	in := &model.PurchaseStatStockSupplierListInput{
		BaseList: ml.BaseList{Sidx: dao.StockBillItem.Columns().ItemId, Sort: "asc"},
		Where:    do.StockBillItem{StoreId: service.BizCtx().GetStoreId(ctx), BillTypeId: consts.BillTypePo},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.TimeRange.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.StartTime,
			Symbol: ml.GT,
		})
	}
	if req.TimeRange.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().CreatedAt,
			Val:    req.TimeRange.EndTime,
			Symbol: ml.LE,
		})
	}
	if req.SupplierId > 0 {
		in.Where.SupplierId = req.SupplierId
	}
	if req.TransportTypeId > 0 {
		in.Where.TransportTypeId = req.TransportTypeId
	}
	if req.StockIdSearch != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().StockBillId,
			Val:    req.StockIdSearch,
			Symbol: ml.LIKE,
		})
	}
	if req.Search != "" {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().OrderId,
			Val:    req.Search,
			Symbol: ml.LIKE,
		})
	}
	if len(req.GroupId) > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().ProductId,
			Val:    dao.ProductSpuGroup.Ctx(ctx).Fields(dao.ProductSpuGroup.Columns().ProductId).WhereIn(dao.ProductSpuGroup.Columns().GroupId, req.GroupId),
			Symbol: ml.IN,
		})
	}
	if req.WarehouseId > 0 {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().WarehouseId,
			Val:    req.WarehouseId,
			Symbol: ml.EQ,
		})
	}
	out, err := service.Purchase().StatStockSupplierList(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatSupplierListRes)(out), nil
}
