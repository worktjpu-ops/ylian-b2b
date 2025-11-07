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

var (
	SellerTradeOrder = cSellerTradeOrder{}
)

type cSellerTradeOrder struct{}

func (c *cSellerTradeOrder) GetSellerOrderWaitShippingCount(ctx context.Context, req *analytics.SellerOrderWaitShippingCountReq) (
	res analytics.SellerOrderWaitShippingCountRes, err error) {
	input := model.AnalyticsSellerOrderWaitShippingCountInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerOrderWaitShippingCount(ctx, &input)
	if err != nil {
		return nil, err
	}

	err = gconv.Scan(result, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) GetSellerOrderWaitShippingList(ctx context.Context, req *analytics.SellerOrderWaitShippingReq) (
	res analytics.SellerOrderWaitShippingRes, err error) {
	input := model.AnalyticsSellerOrderWaitShippingInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, err := service.AnalyticsTrade().GetSellerOrderWaitShipping(ctx, &input)
	if err != nil {
		return nil, err
	}
	res = &result
	return
}

func (c *cSellerTradeOrder) Dashboard(ctx context.Context, req *analytics.SellerOrderDashboardReq) (
	res analytics.SellerOrderDashboardRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	return
}

func (c *cSellerTradeOrder) DashboardTotalCustomer(ctx context.Context, req *analytics.SellerDashboardTotalCustomerReq) (
	res analytics.SellerDashboardTotalCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardTotalCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardTotalTag(ctx context.Context, req *analytics.SellerDashboardTotalTagReq) (
	res analytics.SellerDashboardTotalTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardTotalTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardTotalCustomerTag(ctx context.Context, req *analytics.SellerDashboardTotalCustomerTagReq) (
	res analytics.SellerDashboardTotalCustomerTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardTotalCustomerTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardSalesAmountCustomer(ctx context.Context, req *analytics.SellerDashboardSalesAmountCustomerReq) (
	res analytics.SellerDashboardSalesAmountCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardSalesAmountCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardSalesAmountTag(ctx context.Context, req *analytics.SellerDashboardSalesAmountTagReq) (
	res analytics.SellerDashboardSalesAmountTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardSalesAmountTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardSalesAmountCustomerTag(ctx context.Context, req *analytics.SellerDashboardSalesAmountCustomerTagReq) (
	res analytics.SellerDashboardSalesAmountCustomerTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardSalesAmountCustomerTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardRealAmountCustomer(ctx context.Context, req *analytics.SellerDashboardRealAmountCustomerReq) (
	res analytics.SellerDashboardRealAmountCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardRealAmountCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardRealAmountTag(ctx context.Context, req *analytics.SellerDashboardRealAmountTagReq) (
	res analytics.SellerDashboardRealAmountTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardRealAmountTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardRealAmountCustomerTag(ctx context.Context, req *analytics.SellerDashboardRealAmountCustomerTagReq) (
	res analytics.SellerDashboardRealAmountCustomerTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardRealAmountCustomerTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardSku(ctx context.Context, req *analytics.SellerDashboardSkuReq) (
	res analytics.SellerDashboardSkuRes, err error) {
	res = analytics.SellerDashboardSkuRes{
		Items: make([]*model.SellerDashboardSkuVo, 0),
	}

	input := model.SellerDashboardSkuInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardSku(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardSpuGroup(ctx context.Context, req *analytics.SellerDashboardSpuGroupReq) (
	res analytics.SellerDashboardSpuGroupRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardSpuGroup(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardSpuGroupTag(ctx context.Context, req *analytics.SellerDashboardSpuGroupTagReq) (
	res analytics.SellerDashboardSpuGroupTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardSpuGroupTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardCostAmountCustomer(ctx context.Context, req *analytics.SellerDashboardCostAmountCustomerReq) (
	res analytics.SellerDashboardCostAmountCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardCostAmountCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardCostAmountTag(ctx context.Context, req *analytics.SellerDashboardCostAmountTagReq) (
	res analytics.SellerDashboardCostAmountTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardCostAmountTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardProfitAmountCustomer(ctx context.Context, req *analytics.SellerDashboardProfitAmountCustomerReq) (
	res analytics.SellerDashboardProfitAmountCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardProfitAmountCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) DashboardProfitAmountTag(ctx context.Context, req *analytics.SellerDashboardProfitAmountTagReq) (
	res analytics.SellerDashboardProfitAmountTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	out, err := service.AnalyticsTrade().GetSellerDashboardProfitAmountTag(ctx, &input)

	if err != nil {
		return res, err
	}

	err = gconv.Scan(out, &res)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
	}
	return
}

func (c *cSellerTradeOrder) ExportSalesAmountCustomer(ctx context.Context, req *analytics.ExportSalesAmountCustomerReq) (
	res analytics.ExportSalesAmountCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportSalesAmountCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportSalesAmountTag(ctx context.Context, req *analytics.ExportSalesAmountTagReq) (
	res analytics.ExportSalesAmountTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportSalesAmountTag(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportRealAmountCustomer(ctx context.Context, req *analytics.ExportRealAmountCustomerReq) (
	res analytics.ExportRealAmountCustomerRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportRealAmountCustomer(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportRealAmountTag(ctx context.Context, req *analytics.ExportRealAmountTagReq) (
	res analytics.ExportRealAmountTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportRealAmountTag(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportSku(ctx context.Context, req *analytics.ExportSkuReq) (
	res analytics.ExportSkuRes, err error) {
	input := model.SellerDashboardSkuInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportSku(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportSalesAmountCustomerTag(ctx context.Context, req *analytics.ExportSalesAmountCustomerTagReq) (
	res analytics.ExportSalesAmountCustomerTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportSalesAmountCustomerTag(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportRealAmountCustomerTag(ctx context.Context, req *analytics.ExportRealAmountCustomerTagReq) (
	res analytics.ExportRealAmountCustomerTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportRealAmountCustomerTag(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportTotalTag(ctx context.Context, req *analytics.ExportTotalTagReq) (
	res analytics.ExportTotalTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportTotalTag(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportSpuGroup(ctx context.Context, req *analytics.ExportSpuGroupReq) (
	res analytics.ExportSpuGroupRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportSpuGroup(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}

func (c *cSellerTradeOrder) ExportSpuGroupTag(ctx context.Context, req *analytics.ExportSpuGroupTagReq) (
	res analytics.ExportSpuGroupTagRes, err error) {
	input := model.SellerDashboardInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return res, gerror.New("参数校验失败")
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	err = service.AnalyticsTrade().ExportSpuGroupTag(ctx, &input)

	if err != nil {
		return res, err
	}

	return
}
