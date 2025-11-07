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

func (c *cSellerStock) BillList(ctx context.Context, req *stock.SellerStockBillReq) (res *stock.SellerStockBillRes, err error) {
	in := &model.StockBillListInput{
		BaseList: ml.BaseList{Sidx: dao.StockBill.Columns().CreatedAt, Sort: "desc"}}
	if req.WarehouseId > 0 {
		in.Where.WarehouseId = req.WarehouseId
	}
	if len(req.BillTypeId) > 0 {
		in.Where.BillTypeId = req.BillTypeId
	}
	transportTypeId := []model.TransportTypeEnum{
		consts.StockInPurchase,
		consts.StockInPurchase,
		consts.StockInReturn,
		consts.StockInAllocate,
		consts.StockInInventoryP,
		consts.StockInInit,
		consts.StockInOther,
	}
	if req.Tag == "in" {
		in.Where.TransportTypeId = transportTypeId
	} else {
		in.WhereExt = append(in.WhereExt, &ml.WhereExt{
			Column: dao.StockBill.Columns().TransportTypeId,
			Val:    transportTypeId,
			Symbol: ml.NOT_IN,
		})
	}
	in.Where.StoreId = service.BizCtx().GetUser(ctx).StoreId
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	out, err := service.StockBill().List(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStockBillRes)(out)
	return res, err
}

func (c *cSellerStock) Add(ctx context.Context, req *stock.SellerAddStockBillReq) (res *stock.SellerAddStockBillRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	in := &model.StockAddBillInput{
		StoreId:    user.StoreId,
		BillTypeId: consts.BillTypeIn,
		AdminId:    user.UserId,
		State:      consts.StockStateValid,
	}

	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	actName := ""
	switch req.BillType {
	case "in":
		in.BillTypeId = consts.BillTypeIn
		actName = "入库"
	case "out":
		in.BillTypeId = consts.BillTypeOut
		actName = "出库"
	}
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjStock, "新增"+actName+"单失败")
			return
		}
		desc := fmt.Sprintf("新增%s单: %s", actName, res.StockId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjStock, desc, res.StockId)
	}()
	stockId, err := service.StockBill().Add(ctx, in)
	if err != nil {
		return nil, err
	}

	return &stock.SellerAddStockBillRes{StockId: stockId}, nil
}

func (c *cSellerStock) Audit(ctx context.Context, req *stock.SellerAuditStockBillReq) (out *stock.SellerAuditStockBillRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAudit, consts.LogObjStock, "审核单据", req.StockBillId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActAudit, consts.LogObjStock, fmt.Sprintf("审核单据"), req.StockBillId)
	}()
	user := service.BizCtx().GetUser(ctx)
	err = service.StockBill().AuditBill(ctx, &model.StockAuditBillInput{
		StockBillId: req.StockBillId,
		StoreId:     user.StoreId,
		EmployeeId:  user.UserId,
		State:       consts.StockStateReview,
	})
	return
}

func (c *cSellerStock) Detail(ctx context.Context, req *stock.SellerDetailStockBillReq) (res *stock.SellerDetailStockBillRes, err error) {
	in := &model.StockBillDetailInput{Where: do.StockBillItem{}}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	in.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	in.Where.StockBillId = req.StockBillId
	out, err := service.StockBill().Detail(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerDetailStockBillRes)(out)
	return res, err
}

func (c *cSellerStock) Remove(ctx context.Context, req *stock.SellerRemoveStockBillReq) (res *stock.SellerRemoveStockBillRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActPurge, consts.LogObjStock, "删除单据", req.StockBillId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActPurge, consts.LogObjStock, fmt.Sprintf("删除单据"), req.StockBillId)
	}()
	out, err := service.StockBill().MakeAsState(ctx, &model.StockBillMakeAsInput{
		StockId: req.StockBillId,
		StoreId: service.BizCtx().GetStoreId(ctx),
		State:   consts.StockStateRemove,
	})
	res = (*stock.SellerRemoveStockBillRes)(&out)
	return res, err
}

func (c *cSellerStock) MarkAsInvalid(ctx context.Context, req *stock.SellersInvalidStockBillReq) (res *stock.SellersInvalidStockBillRes, err error) {
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActRestore, consts.LogObjStock, "作废单据", req.StockBillId)
			return
		}
		_ = service.LogAction().Success(ctx, consts.LogActRestore, consts.LogObjStock, fmt.Sprintf("作废单据"), req.StockBillId)
	}()
	out, err := service.StockBill().MakeAsState(ctx, &model.StockBillMakeAsInput{
		StockId: req.StockBillId,
		StoreId: service.BizCtx().GetStoreId(ctx),
		State:   consts.StockStateInvalid,
	})
	if err != nil {
		return nil, err
	}
	res = (*stock.SellersInvalidStockBillRes)(&out)
	return res, err
}

func (c *cSellerStock) OperationLog(ctx context.Context, req *stock.SellerStockBillLogReq) (res *stock.SellerStockBillLogRes, err error) {
	out, err := service.LogAction().GetRelatedList(ctx, &model.LogActionRelatedListInput{
		StoreId:      service.BizCtx().GetStoreId(ctx),
		RelatedId:    req.StockId,
		ActionTypeId: consts.LogObjStock,
	})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerStockBillLogRes)(out), err
}
