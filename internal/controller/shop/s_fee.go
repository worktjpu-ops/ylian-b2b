package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerFee = cSellerFee{}
)

type cSellerFee struct{}

func (c *cSellerFee) CheckUsePc(ctx context.Context, req *shop.SellerFeeConfigCheckUsePcReq) (res *shop.SellerFeeConfigCheckUsePcRes, err error) {

	var flag, errSrv = service.StoreFee().CheckUsePc(ctx, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.SellerFeeConfigCheckUsePcRes{
		IsCanUse: flag,
	}

	return res, nil
}
func (c *cSellerFee) FeeConfig(ctx context.Context, req *shop.SellerFeeConfigReq) (res *shop.SellerFeeConfigRes, err error) {

	var result, errSrv = service.StoreFee().GetPlatformFee(ctx, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.SellerFeeConfigRes)(result)
	return res, nil
}
func (c *cSellerFee) GetStoreFee(ctx context.Context, req *shop.SellerFeeConfigDetailReq) (res *shop.SellerFeeConfigDetailRes, err error) {
	var result, errList = service.StoreFee().GetStoreFee(ctx, service.BizCtx().GetStoreId(ctx))
	if errList != nil {
		return nil, errList
	}
	res = (*shop.SellerFeeConfigDetailRes)(result)

	return res, nil
}

func (c *cSellerFee) FeeSrvList(ctx context.Context, req *shop.SellerFeeSrvListReq) (res *shop.SellerFeeSrvListRes, err error) {
	input := model.StoreFeeSrvListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.StoreFee().GetStoreFeeSrvList(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	res = (*shop.SellerFeeSrvListRes)(result)

	return res, nil
}
