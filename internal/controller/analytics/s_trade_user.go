package analytics

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/analytics"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerTradeUser = cSellerTradeUser{}
)

type cSellerTradeUser struct{}

func (c *cSellerTradeUser) GetSellerTradeUserCount(ctx context.Context, req *analytics.SellerTradeUserCountReq) (
	res analytics.SellerTradeUserCountRes, err error) {
	input := model.AnalyticsTradeUserCountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetTradeUserCount(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerTradeUserList(ctx context.Context, req *analytics.SellerTradeUserReq) (
	res *analytics.SellerTradeUserRes, err error) {
	input := model.AnalyticsTradeUserInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetTradeUser(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerFollowMeCount(ctx context.Context, req *analytics.SellerFollowMeCountReq) (
	res analytics.SellerFollowMeCountRes, err error) {
	input := model.AnalyticsSellerFollowMeCountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerFollowMeCount(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerFollowMeList(ctx context.Context, req *analytics.SellerFollowMeReq) (
	res *analytics.SellerFollowMeRes, err error) {
	input := model.AnalyticsSellerFollowMeInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerFollowMe(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerBrowseMeList(ctx context.Context, req *analytics.SellerBrowseMeReq) (
	res *analytics.SellerBrowseMeRes, err error) {
	input := model.AnalyticsSellerBrowseMeInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.StartTime = gtime.Now().AddDate(-1, 0, 0)
	input.EndTime = gtime.Now()

	result, err := service.AnalyticsTrade().GetSellerBrowseMe(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerStockWarnList(ctx context.Context, req *analytics.SellerStockWarnReq) (
	res *analytics.SellerStockWarnRes, err error) {
	input := model.AnalyticsSellerStockWarnInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerStockWarn(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerOrderReceivableCount(ctx context.Context, req *analytics.SellerOrderReceivableCountReq) (
	res analytics.SellerOrderReceivableCountRes, err error) {
	input := model.AnalyticsSellerOrderReceivableCountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	res, err = service.AnalyticsTrade().GetSellerOrderReceivableCount(ctx, &input)
	return
}

func (c *cSellerTradeUser) GetSellerOrderReceivableList(ctx context.Context, req *analytics.SellerOrderReceivableReq) (
	res *analytics.SellerOrderReceivableRes, err error) {
	input := model.AnalyticsSellerOrderReceivableInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerOrderReceivable(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerOrderReceivableAmount(ctx context.Context, req *analytics.SellerOrderReceivableAmountCountReq) (
	res analytics.SellerOrderReceivableAmountCountRes, err error) {
	input := model.AnalyticsSellerOrderReceivableAmountCountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	res, err = service.AnalyticsTrade().GetSellerOrderReceivableAmountCount(ctx, &input)
	return
}

func (c *cSellerTradeUser) GetSellerOrderReceivableAmountList(ctx context.Context, req *analytics.SellerOrderReceivableAmountReq) (
	res *analytics.SellerOrderReceivableAmountRes, err error) {
	input := model.AnalyticsSellerOrderReceivableAmountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerOrderReceivableAmount(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerOrderReceivableBuyer(ctx context.Context, req *analytics.SellerOrderReceivableBuyerCountReq) (
	res analytics.SellerOrderReceivableBuyerCountRes, err error) {
	input := model.AnalyticsSellerOrderReceivableBuyerCountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	res, err = service.AnalyticsTrade().GetSellerOrderReceivableBuyerCount(ctx, &input)
	return
}

func (c *cSellerTradeUser) GetSellerOrderReceivableBuyerList(ctx context.Context, req *analytics.SellerOrderReceivableBuyerReq) (
	res *analytics.SellerOrderReceivableBuyerRes, err error) {
	input := model.AnalyticsSellerOrderReceivableBuyerInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerOrderReceivableBuyer(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeUser) GetSellerOrderTrend(ctx context.Context, req *analytics.SellerOrderTrendReq) (
	res *analytics.SellerOrderTrendRes, err error) {
	input := model.AnalyticsSellerOrderTrendInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerOrderTrend(ctx, &input)
	if err != nil {
		return nil, err
	}
	res = &analytics.SellerOrderTrendRes{}
	*res = analytics.SellerOrderTrendRes(result)
	return
}

func (c *cSellerTradeUser) GetSellerOrderStat(ctx context.Context, req *analytics.SellerOrderStatReq) (
	res *analytics.SellerOrderStatRes, err error) {
	input := model.AnalyticsSellerOrderStatInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetAnalyticsSellerOrderStat(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}
