package trade

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerOrderInvoice = cBuyerOrderInvoice{}
)

type cBuyerOrderInvoice struct{}

// List 订单发票管理表-分页列表查询
func (c *cBuyerOrderInvoice) List(ctx context.Context, req *trade.BuyerOrderInvoiceListReq) (res *trade.BuyerOrderInvoiceListRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	req.UserId = userId

	input := do.OrderInvoiceListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	var result, error = service.OrderInvoice().List(ctx, &input)

	if error != nil {
		err = error
	}

	gconv.Scan(result, &res)

	return
}

// Add 申请订单发票
func (c *cBuyerOrderInvoice) Add(ctx context.Context, req *trade.BuyerOrderInvoiceAddReq) (res *trade.BuyerOrderInvoiceAddRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	req.UserId = userId

	input := do.OrderInvoice{}
	gconv.Scan(req, &input)

	var result, error = service.OrderInvoice().Add(ctx, &input)

	if error != nil {
		err = error
	}

	res = &trade.BuyerOrderInvoiceAddRes{
		OrderInvoiceId: uint(result),
	}

	return
}

// Edit 编辑
func (c *cBuyerOrderInvoice) Edit(ctx context.Context, req *trade.BuyerOrderInvoiceEditReq) (res *trade.BuyerOrderInvoiceEditRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	req.UserId = userId

	input := do.OrderInvoice{}
	gconv.Scan(req, &input)

	var result, error = service.OrderInvoice().Edit(ctx, &input)

	if error != nil {
		err = error
	}

	res = &trade.BuyerOrderInvoiceEditRes{
		OrderInvoiceId: uint(result),
	}

	return
}
