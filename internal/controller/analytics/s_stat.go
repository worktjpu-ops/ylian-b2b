package analytics

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/analytics"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerStat = cSellerStat{}
)

type cSellerStat struct{}

func (c *cSellerStat) StatOrderState(ctx context.Context, req *analytics.SellerOrderStateStatReq) (res *analytics.SellerOrderStateStatRes, err error) {
	input := model.SellerOrderStateStatInput{}

	if err = gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, errSrv := service.AnalyticsForSeller().StatOrderState(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*analytics.SellerOrderStateStatRes)(result)
	return res, nil
}
