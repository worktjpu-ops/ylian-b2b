package trade

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerWalletOrder = cBuyerWalletOrder{}
)

type cBuyerWalletOrder struct{}

func (c *cBuyerWalletOrder) List(ctx context.Context, req *trade.BuyerWalletOrderListReq) (res *trade.BuyerWalletOrderListRes, err error) {
	input := &model.WalletOrderListInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	var result, errSrv = service.WalletOrder().List(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.BuyerWalletOrderListRes)(result)

	return
}

func (c *cBuyerWalletOrder) Detail(ctx context.Context, req *trade.BuyerWalletOrderDetailReq) (res *trade.BuyerWalletOrderDetailRes, err error) {
	input := &model.WalletOrderDetailInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}

	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	var result, errSrv = service.WalletOrder().Detail(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}

	if result == nil {
		return nil, gerror.New("没有该充值、提现订单号")
	}

	if uint(result.StoreId) != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.New("找不到所属的充值、提现订单号")
	}

	res = (*trade.BuyerWalletOrderDetailRes)(result)

	return
}
