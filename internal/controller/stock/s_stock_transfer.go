package stock

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerStockTransfer = cSellerStockTransfer{}
)

type cSellerStockTransfer struct{}

func (c *cSellerStockTransfer) List(ctx context.Context, req *stock.SellerStockTransferListReq) (res *stock.SellerStockTransferListRes, err error) {
	in := &model.StockTransferListInput{
		BaseList: ml.BaseList{Sidx: dao.TransferBill.Columns().CreatedAt, Sort: "desc"},
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.FromWarehouseId > 0 {
		in.Where.FromWarehouseId = req.FromWarehouseId
	}
	if req.ToWarehouseId > 0 {
		in.Where.ToWarehouseId = req.ToWarehouseId
	}
	if req.State > 0 {
		in.Where.State = req.State
	}
	if req.TimeRange.StartTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.TransferBill.Columns().CreatedAt,
			Val:    req.TimeRange.StartTime,
			Symbol: ml.GT,
		})
	}
	if req.TimeRange.EndTime != nil {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.TransferBill.Columns().CreatedAt,
			Val:    req.TimeRange.EndTime,
			Symbol: ml.LE,
		})
	}
	in.Where.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.StockTransfer().List(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStockTransferListRes)(out)
	return res, err
}

func (c *cSellerStockTransfer) Add(ctx context.Context, req *stock.SellerCreateStockTransferReq) (res *stock.SellerCreateStockTransferRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	in := &model.StockTransferCreateBillInput{
		StoreId: user.StoreId,
		UserId:  user.UserId,
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	if req.FromWarehouseId == req.ToWarehouseId {
		return nil, gerror.New("转出仓库不能与转入仓库相同")
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjStock, "新增转仓单失败")
			return
		}
		desc := fmt.Sprintf("新增%s单: %s", "转仓", res.BillId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjStock, desc, res.BillId)
	}()
	billId, err := service.StockTransfer().Create(ctx, in)
	if err != nil {
		return nil, err
	}

	return &stock.SellerCreateStockTransferRes{BillId: billId}, nil
}

func (c *cSellerStockTransfer) OverallAudit(ctx context.Context, req *stock.SellerOverallAuditStockTransferReq) (out *stock.SellerOverallAuditStockTransferRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjStock, "审核转出转入转仓单失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjStock, fmt.Sprintf("审核转出转入转仓单"), req.BillId)
	}()
	user := service.BizCtx().GetUser(ctx)
	err = service.StockTransfer().OverallAudit(ctx, &model.StockTransferOverallAuditInput{
		BillId:       req.BillId,
		StoreId:      user.StoreId,
		UserId:       user.UserId,
		TransferType: "out-in",
	})
	return
}

func (c *cSellerStockTransfer) OutAudit(ctx context.Context, req *stock.SellerOutAuditStockTransferReq) (out *stock.SellerOutAuditStockTransferRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjStock, "审核转出转仓单失败")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjStock, fmt.Sprintf("审核转出转仓单"), req.BillId)
	}()
	user := service.BizCtx().GetUser(ctx)
	err = service.StockTransfer().OverallAudit(ctx, &model.StockTransferOverallAuditInput{
		BillId:       req.BillId,
		StoreId:      user.StoreId,
		UserId:       user.UserId,
		TransferType: "out",
	})
	return
}

func (c *cSellerStockTransfer) InAudit(ctx context.Context, req *stock.SellerInAuditStockTransferReq) (out *stock.SellerInAuditStockTransferRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjStock, "审核转入转仓单")
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjStock, fmt.Sprintf("审核转入转仓单"), req.BillId)
	}()
	user := service.BizCtx().GetUser(ctx)
	err = service.StockTransfer().OverallAudit(ctx, &model.StockTransferOverallAuditInput{
		BillId:       req.BillId,
		StoreId:      user.StoreId,
		UserId:       user.UserId,
		TransferType: "in",
	})
	return
}

func (c *cSellerStockTransfer) Detail(ctx context.Context, req *stock.SellerShowStockTransferReq) (res *stock.SellerShowStockTransferRes, err error) {
	in := &model.StockTransferDetailInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	in.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	in.Where.BillId = req.BillId
	out, err := service.StockTransfer().Detail(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerShowStockTransferRes)(out)
	return res, err
}

func (c *cSellerStockTransfer) OperationLog(ctx context.Context, req *stock.SellerTransferLogReq) (res *stock.SellerTransferLogRes, err error) {
	out, err := service.LogAction().GetRelatedList(ctx, &model.LogActionRelatedListInput{
		StoreId:      service.BizCtx().GetStoreId(ctx),
		RelatedId:    req.BillId,
		ActionTypeId: consts.LogObjStock,
	})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerTransferLogRes)(out), err
}
