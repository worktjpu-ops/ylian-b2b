package stock

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

func (c *cSellerPurchase) ListReturn(ctx context.Context, req *stock.SellerPurchaseReturnReq) (res *stock.SellerPurchaseReturnRes, err error) {
	in := &model.PurchaseListInput{
		BaseList: ml.BaseList{Sidx: dao.SupplierOrder.Columns().CreatedAt, Sort: "desc"},
		Where:    do.SupplierOrder{OrderType: consts.PurchaseOrderReturn, StoreId: service.BizCtx().GetStoreId(ctx)},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.TimeRange.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrder.Columns().CreatedAt,
			Val:    req.TimeRange.StartTime,
			Symbol: ml.GT,
		})
	}
	if req.TimeRange.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.SupplierOrder.Columns().CreatedAt,
			Val:    req.TimeRange.EndTime,
			Symbol: ml.LE,
		})
	}
	out, err := service.Purchase().List(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseReturnRes)(out), err
}

func (c *cSellerPurchase) CreateReturn(ctx context.Context, req *stock.SellerAddPurchaseReturnReq) (res *stock.SellerAddPurchaseReturnRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	in := &model.PurchaseCreateInput{
		UserId:    user.UserId,
		StoreId:   user.StoreId,
		OrderType: consts.PurchaseOrderReturn,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjPurchaseReturnOrder, "新增采购退单失败")
			return
		}
		desc := fmt.Sprintf("新增采购退单: %s", res.OrderId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjPurchaseReturnOrder, desc, res.OrderId)
	}()
	out, err := service.Purchase().Create(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerAddPurchaseReturnRes)(out), err
}

func (c *cSellerPurchase) DetailReturn(ctx context.Context, req *stock.SellerDetailPurchaseReturnReq) (res *stock.SellerDetailPurchaseReturnRes, err error) {
	in := &model.PurchaseDetailInput{
		Where: do.SupplierOrder{
			OrderId:   req.OrderId,
			StoreId:   service.BizCtx().GetStoreId(ctx),
			OrderType: consts.PurchaseOrderReturn,
		},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	out, err := service.Purchase().Detail(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerDetailPurchaseReturnRes)(out), err
}

func (c *cSellerPurchase) AuditReturn(ctx context.Context, req *stock.SellerAuditPurchaseReturnReq) (_ *stock.SellerAuditPurchaseReturnRes, err error) {
	in := &model.PurchaseAuditInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		OrderType: consts.PurchaseOrderReturn,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjPurchaseReturnOrder, "审核采购退单失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjPurchaseReturnOrder, "审核采购退单", req.OrderId)
	}()
	err = service.Purchase().Audit(ctx, in)
	if err != nil {
		return nil, err
	}
	return nil, err
}

func (c *cSellerPurchase) ReturnSignStock(ctx context.Context, req *stock.SellerPurchaseReturnSignStockReq) (res *stock.SellerPurchaseReturnSignStockRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	in := &model.PurchaseSignStockInput{
		OrderId:   req.OrderId,
		StoreId:   user.StoreId,
		UserId:    user.UserId,
		OrderType: consts.PurchaseOrderReturn,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjPurchaseReturnOrder, "采购退单出库失败")
			return
		}
		desc := fmt.Sprintf("采购退单出库: %s", res.StockId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjPurchaseReturnOrder, desc, req.OrderId)
	}()
	out, err := service.Purchase().SignToStock(ctx, in)
	if err != nil {
		return nil, err
	}
	return &stock.SellerPurchaseReturnSignStockRes{OrderId: req.OrderId, StockId: out.StockId}, err
}

func (c *cSellerPurchase) ReturnInOutRecords(ctx context.Context, req *stock.SellerPurchaseReturnRecordsReq) (res *stock.SellerPurchaseReturnRecordsRes, err error) {
	in := &model.PurchaseBillInput{
		BaseList: ml.BaseList{Sort: "desc", Sidx: "created_at"},
		Where: do.StockBill{
			StoreId:    service.BizCtx().GetStoreId(ctx),
			OrderId:    req.OrderId,
			BillTypeId: consts.BillTypePo,
		},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	records, err := service.Purchase().BillRecords(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseReturnRecordsRes)(records), err
}

func (c *cSellerPurchase) ReturnOperationLog(ctx context.Context, req *stock.SellerPurchaseReturnLogReq) (res *stock.SellerPurchaseReturnLogRes, err error) {
	out, err := service.LogAction().GetRelatedList(ctx, &model.LogActionRelatedListInput{
		StoreId:      service.BizCtx().GetStoreId(ctx),
		RelatedId:    req.OrderId,
		ActionTypeId: []any{consts.LogObjPurchaseReturnOrder, consts.LogObjPurchaseOrderPayment},
	})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseReturnLogRes)(out), err
}
