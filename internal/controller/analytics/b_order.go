package analytics

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/analytics"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerOrder = cBuyerOrder{}
)

type cBuyerOrder struct{}

func (c *cBuyerOrder) Amount(ctx context.Context, req *analytics.BuyerOrderAmountReq) (res *analytics.BuyerOrderAmountRes, err error) {
	input := model.BuyerAnalyticsInput{}

	if err = gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)

	result, errSrv := service.AnalyticsForBuyer().StatOrderAmount(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &analytics.BuyerOrderAmountRes{
		Amount: result,
	}
	return res, nil
}

func (c *cBuyerOrder) AmountGraph(ctx context.Context, req *analytics.BuyerOrderAmountGraphReq) (res *analytics.BuyerOrderAmountGraphRes, err error) {
	input := model.BuyerAnalyticsInput{}

	if err = gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)

	result, errSrv := service.AnalyticsForBuyer().GetOrderAmountGraph(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*analytics.BuyerOrderAmountGraphRes)(result)
	return res, nil
}

func (c *cBuyerOrder) PtPriceCmp(ctx context.Context, req *analytics.BuyerPtPriceCmpReq) (res *analytics.BuyerPtPriceCmpRes, err error) {
	input := model.BuyerPtPriceCmpInput{}

	if err = gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)

	result, errSrv := service.AnalyticsForBuyer().GetPtPriceCmpList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	if err = gconv.Scan(result, &res); err != nil {
		return nil, err
	}
	return res, nil
}
