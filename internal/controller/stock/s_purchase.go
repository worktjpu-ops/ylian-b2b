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

var (
	SellerPurchase = cSellerPurchase{}
)

type cSellerPurchase struct{}

func (c *cSellerPurchase) List(ctx context.Context, req *stock.SellerPurchaseReq) (res *stock.SellerPurchaseRes, err error) {
	in := &model.PurchaseListInput{
		BaseList: ml.BaseList{Sidx: dao.SupplierOrder.Columns().CreatedAt, Sort: "desc"},
		Where: do.SupplierOrder{
			OrderType: consts.PurchaseOrder,
			StoreId:   service.BizCtx().GetStoreId(ctx),
		},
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
	return (*stock.SellerPurchaseRes)(out), err
}

func (c *cSellerPurchase) Create(ctx context.Context, req *stock.SellerAddPurchaseReq) (res *stock.SellerAddPurchaseRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	in := &model.PurchaseCreateInput{
		UserId:    user.UserId,
		StoreId:   user.StoreId,
		OrderType: consts.PurchaseOrder,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjPurchaseOrder, "新增采购单失败")
			return
		}
		desc := fmt.Sprintf("新增采购单: %s", res.OrderId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjPurchaseOrder, desc, res.OrderId)
	}()
	out, err := service.Purchase().Create(ctx, in)
	if err != nil {
		return nil, err
	}
	return (*stock.SellerAddPurchaseRes)(out), err
}

func (c *cSellerPurchase) Detail(ctx context.Context, req *stock.SellerDetailPurchaseReq) (res *stock.SellerDetailPurchaseRes, err error) {
	in := &model.PurchaseDetailInput{
		Where: do.SupplierOrder{
			OrderId:   req.OrderId,
			StoreId:   service.BizCtx().GetStoreId(ctx),
			OrderType: consts.PurchaseOrder,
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
	return (*stock.SellerDetailPurchaseRes)(out), err
}

func (c *cSellerPurchase) Audit(ctx context.Context, req *stock.SellerAuditPurchaseReq) (_ *stock.SellerAuditPurchaseRes, err error) {
	in := &model.PurchaseAuditInput{
		StoreId:   service.BizCtx().GetStoreId(ctx),
		OrderType: consts.PurchaseOrder,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjPurchaseOrder, "审核采购单失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjPurchaseOrder, "审核采购单", req.OrderId)
	}()
	err = service.Purchase().Audit(ctx, in)
	if err != nil {
		return nil, err
	}
	return nil, err
}

func (c *cSellerPurchase) SignStock(ctx context.Context, req *stock.SellerPurchaseSignStockReq) (res *stock.SellerPurchaseSignStockRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	in := &model.PurchaseSignStockInput{
		OrderId:   req.OrderId,
		StoreId:   user.StoreId,
		UserId:    user.UserId,
		OrderType: consts.PurchaseOrder,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjPurchaseOrder, "采购单入库失败")
			return
		}
		desc := fmt.Sprintf("采购单入库: %s", res.StockId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjPurchaseOrder, desc, req.OrderId)
	}()
	out, err := service.Purchase().SignToStock(ctx, in)
	if err != nil {
		return nil, err
	}
	return &stock.SellerPurchaseSignStockRes{OrderId: req.OrderId, StockId: out.StockId}, err
}

func (c *cSellerPurchase) InOutRecords(ctx context.Context, req *stock.SellerPurchaseRecordsReq) (res *stock.SellerPurchaseRecordsRes, err error) {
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
	return (*stock.SellerPurchaseRecordsRes)(records), err
}

func (c *cSellerPurchase) OperationLog(ctx context.Context, req *stock.SellerPurchaseLogReq) (res *stock.SellerPurchaseLogRes, err error) {
	out, err := service.LogAction().GetRelatedList(ctx, &model.LogActionRelatedListInput{
		StoreId:      service.BizCtx().GetStoreId(ctx),
		RelatedId:    req.OrderId,
		ActionTypeId: []any{consts.LogObjPurchaseOrder, consts.LogObjPurchaseOrderPayment},
	})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseLogRes)(out), err
}
