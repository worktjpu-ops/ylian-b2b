package stock

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

func (c *cSellerPurchase) ListReturnPayment(ctx context.Context, req *stock.SellerPurchaseListReturnPaymentReq) (res stock.SellerPurchaseListReturnPaymentRes, err error) {
	in := &model.PurchaseListPaymentInput{}
	in.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	in.Where.OrderId = req.OrderId
	in.Where.Enable = true
	return service.PurchasePayment().List(ctx, in)
}

func (c *cSellerPurchase) StatReturn(ctx context.Context, req *stock.SellerPurchaseStatReturnPaymentReq) (res *stock.SellerPurchaseStatReturnPaymentRes, err error) {
	out, err := service.PurchasePayment().Stat(ctx, &model.PurchaseStatPaymentInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
		OrderId: req.OrderId,
	})
	if err != nil {
		return nil, err
	}
	return (*stock.SellerPurchaseStatReturnPaymentRes)(out), nil
}

func (c *cSellerPurchase) AddReturnPayment(ctx context.Context, req *stock.SellerPurchaseAddReturnPaymentReq) (res *stock.SellerPurchaseAddReturnPaymentRes, err error) {
	in := &model.PurchaseListInput{BaseList: ml.BaseList{Sidx: dao.SupplierOrder.Columns().CreatedAt, Sort: "desc"}}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	user := service.BizCtx().GetUser(ctx)
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActAdd, consts.LogObjPurchaseOrderPayment, "新增采购退单支付记录失败")
			return
		}
		desc := fmt.Sprintf("新增采购退单支付记录: %s， id %d", req.OrderId, res.PayId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjPurchaseOrderPayment, desc, req.OrderId)
	}()
	out, err := service.PurchasePayment().Create(ctx, &model.PurchaseCreatePaymentInput{
		UserId:       user.UserId,
		StoreId:      user.StoreId,
		OrderId:      req.OrderId,
		Amount:       req.Amount,
		PayTime:      req.PayTime,
		TradeTypeId:  consts.TradeTypePurchaseRefund,
		OrderType:    consts.PurchaseOrderReturn,
		PayAccountId: req.PayAccountId,
		Remark:       req.Remark,
	})

	if err != nil {
		return nil, err
	}
	res = (*stock.SellerPurchaseAddReturnPaymentRes)(out)
	return
}

func (c *cSellerPurchase) MarkReturnAsInvalid(ctx context.Context, req *stock.SellerPurchaseInvalidReturnPaymentReq) (res *stock.SellerPurchaseInvalidReturnPaymentRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	defer func() {
		if err != nil {
			_ = service.LogAction().Fail(ctx, consts.LogActRestore, consts.LogObjPurchaseOrderPayment, "作废采购退单支付记录失败")
			return
		}
		desc := fmt.Sprintf("作废采购退单支付记录: %s， id %d", req.OrderId, req.PayId)
		_ = service.LogAction().Success(ctx, consts.LogActRestore, consts.LogObjPurchaseOrderPayment, desc, req.OrderId)
	}()
	err = service.PurchasePayment().MarkAsDisable(ctx, &model.PurchasePaymentMakeAsInput{
		PayId:       req.PayId,
		OrderId:     req.OrderId,
		StoreId:     user.StoreId,
		UserId:      user.UserId,
		TradeTypeId: consts.TradeTypePurchaseRefund,
		OrderType:   consts.PurchaseOrderReturn,
		VoidRemark:  req.VoidRemark,
	})
	return nil, err
}
