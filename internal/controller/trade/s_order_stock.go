package trade

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerOrderStock = cSellerOrderStock{}
)

type cSellerOrderStock struct{}

func (c *cSellerOrderStock) List(ctx context.Context, req *trade.SellerOrderStockListReq) (res *trade.SellerOrderStockListRes, err error) {
	input := model.OrderStockListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.StockBill().GetOrderStockList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.SellerOrderStockListRes)(&result)
	return res, nil
}

func (c *cSellerOrderStock) Detail(ctx context.Context, req *trade.SellerOrderStockDetailReq) (res *trade.SellerOrderStockDetailRes, err error) {
	input := model.OrderStockListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.StockBill().GetOrderStockDetail(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	if result == nil {
		return nil, nil
	}

	res = (*trade.SellerOrderStockDetailRes)(&result)
	return res, nil
}
