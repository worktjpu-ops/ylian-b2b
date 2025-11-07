package analytics

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/analytics"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

func (c *cYLAnalytics) GetTotalTradeUserList(ctx context.Context, req *analytics.TotalTradeUserReq) (res *analytics.TotalTradeUserRes, err error) {
	input := model.AnalyticsTotalTradeUserInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}

	result, err := service.AnalyticsUser().GetTotalTradeUser(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cYLAnalytics) GetTotalTradeSellerList(ctx context.Context, req *analytics.TotalTradeSellerReq) (res *analytics.TotalTradeSellerRes, err error) {
	input := model.AnalyticsTotalTradeUserInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}

	result, err := service.AnalyticsUser().GetTotalTradeSeller(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cYLAnalytics) GetOrderTopSellerList(ctx context.Context, req *analytics.OrderTopSellerReq) (res analytics.OrderTopSellerRes, err error) {
	input := model.AnalyticsOrderTopUserInput{PaginationInput: model.PaginationInput{Size: 10}}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}

	return service.AnalyticsUser().GetOrderTopUser(ctx, &input)
}

func (c *cYLAnalytics) GetOrderTopBuyerList(ctx context.Context, req *analytics.OrderTopBuyerReq) (res analytics.OrderTopBuyerRes, err error) {
	input := model.AnalyticsOrderTopUserInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}

	return service.AnalyticsUser().GetOrderTopBuyer(ctx, &input)
}
