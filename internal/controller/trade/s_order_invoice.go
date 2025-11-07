package trade

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerOrderInvoice = cSellerOrderInvoice{}
)

type cSellerOrderInvoice struct{}

// =================== 管理端使用 =========================
func (c *cSellerOrderInvoice) List(ctx context.Context, req *trade.SellerOrderInvoiceListReq) (res *trade.SellerOrderInvoiceListRes, err error) {
	input := do.OrderInvoiceListInput{}
	gconv.Scan(req, &input)

	var result, error = service.OrderInvoice().List(ctx, &input)

	if error != nil {
		err = error
	}

	gconv.Scan(result, &res)

	return
}

// Add 新增
func (c *cSellerOrderInvoice) Add(ctx context.Context, req *trade.SellerOrderInvoiceAddReq) (res *trade.SellerOrderInvoiceEditRes, err error) {
	input := do.OrderInvoice{}
	gconv.Scan(req, &input)

	var result, error = service.OrderInvoice().Add(ctx, &input)

	if error != nil {
		err = error
	}

	res = &trade.SellerOrderInvoiceEditRes{
		OrderInvoiceId: uint(result),
	}

	return
}

// Edit 编辑
func (c *cSellerOrderInvoice) Edit(ctx context.Context, req *trade.SellerOrderInvoiceEditReq) (res *trade.SellerOrderInvoiceEditRes, err error) {

	input := do.OrderInvoice{}
	gconv.Scan(req, &input)

	var result, error = service.OrderInvoice().Edit(ctx, &input)

	if error != nil {
		err = error
	}

	res = &trade.SellerOrderInvoiceEditRes{
		OrderInvoiceId: uint(result),
	}

	return
}

// Remove 删除
func (c *cSellerOrderInvoice) Remove(ctx context.Context, req *trade.SellerOrderInvoiceRemoveReq) (res *trade.SellerOrderInvoiceRemoveRes, err error) {
	var _, error = service.OrderInvoice().Remove(ctx, req.OrderInvoiceId)

	if error != nil {
		err = error
	}

	res = &trade.SellerOrderInvoiceRemoveRes{}

	return
}
