package trade

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerOrderLogistics = cSellerOrderLogistics{}
)

type cSellerOrderLogistics struct{}

func (c *cSellerOrderLogistics) List(ctx context.Context, req *trade.SellerOrderLogisticsListReq) (res *trade.SellerOrderLogisticsListRes, err error) {
	input := model.LogisticListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.OrderLogistics().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.SellerOrderLogisticsListRes)(&result)
	return res, nil
}

func (c *cSellerOrderLogistics) Detail(ctx context.Context, req *trade.SellerOrderLogisticsDetailReq) (res *trade.SellerOrderLogisticsDetailRes, err error) {
	input := model.LogisticListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.OrderLogistics().GetDetail(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if result == nil {
		return nil, nil
	}
	res = (*trade.SellerOrderLogisticsDetailRes)(result)
	return res, nil
}

// Add 新增
func (c *cSellerOrderLogistics) Add(ctx context.Context, req *trade.SellerOrderLogisticsAddReq) (res *trade.SellerOrderLogisticsEditRes, err error) {
	input := req.OrderLogisticAddInput
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.LogisticState = consts.LogisticsStatePending

	var errSrv = service.OrderLogistics().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerOrderLogisticsEditRes{}

	return res, nil
}

// Shipping 编辑
func (c *cSellerOrderLogistics) Shipping(ctx context.Context, req *trade.SellerOrderLogisticsShippingReq) (res *trade.SellerOrderLogisticsEditRes, err error) {
	input := req.OrderLogisticShippingInput
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.LogisticState = consts.LogisticsStateShipped

	var errSrv = service.OrderLogistics().Shipping(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerOrderLogisticsEditRes{}

	return res, nil
}

// Remove 删除
func (c *cSellerOrderLogistics) Remove(ctx context.Context, req *trade.SellerOrderLogisticsRemoveReq) (res *trade.SellerOrderLogisticsRemoveRes, err error) {
	var _, errSrv = service.OrderLogistics().Remove(ctx, req.OrderLogisticsId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerOrderLogisticsRemoveRes{}

	return
}

func (c *cSellerOrderLogistics) ListExpress(ctx context.Context, req *trade.SellerExpressListReq) (res *trade.SellerExpressListRes, err error) {
	input := do.ExpressBaseListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	if !g.IsEmpty(req.Search) {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.ExpressBase.Columns().ExpressName,
			Val:    "%" + req.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(req.ExpressId) {
		input.WhereExt = append(input.WhereExt, &ml.WhereExt{
			Column: dao.ExpressBase.Columns().ExpressId,
			Val:    req.ExpressId,
			Symbol: ml.EQ,
		})
	}

	var result, errSrv = service.ExpressBase().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cSellerOrderLogistics) SkuShippingAddress(ctx context.Context, req *trade.SkuShippingAddressListReq) (res *trade.SkuShippingAddressListRes, err error) {

	var result, errSrv = service.OrderLogistics().GetShippingAddressBySku(ctx, req.OrderItemId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.SkuShippingAddressListRes)(&result)

	return res, nil
}
