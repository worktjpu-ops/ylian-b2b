package trade

import (
	"context"

	"yinglianai.com/api/trade"
	"yinglianai.com/internal/service"
)

func (c *cSellerOrder) GetConsumeTrade(ctx context.Context, req *trade.SellerOrderConsumeTradeReq) (res *trade.SellerOrderConsumeTradeRes, err error) {

	var result, errSrv = service.SellerOrder().GetConsumeTrade(ctx, req.OrderId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.SellerOrderConsumeTradeRes)(result)
	return res, nil
}
