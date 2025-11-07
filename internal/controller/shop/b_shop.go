package shop

import (
	"context"

	"yinglianai.com/internal/consts"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerShop = cBuyerShop{}
)

type cBuyerShop struct{}

// ListSearchSeller 搜索供应商列表
func (c *cBuyerShop) ListSearchSeller(ctx context.Context, req *shop.BuyerSearchSellerListReq) (res *shop.BuyerSearchSellerListRes, err error) {
	input := model.GlobalCoStoreInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, errSrv := service.StoreBase().GetCoSellerOfBuyerList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.BuyerSearchSellerListRes)(result)

	return
}

// ListSearchCSeller 搜索合作供应商列表
func (c *cBuyerShop) ListSearchCSeller(ctx context.Context, req *shop.BuyerSearchCSellerListReq) (res *shop.BuyerSearchCSellerListRes, err error) {
	input := model.SearchStoreListInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreType = consts.StoreTypeSeller
	input.FStoreType = consts.StoreTypeBuyer
	input.ShowStoreInfoFlag = true
	input.ShowFavoriteFlag = true

	result, errSrv := service.StoreBase().SearchStore(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}

// ListRecommendSeller 推荐供应商列表
func (c *cBuyerShop) ListRecommendSeller(ctx context.Context, req *shop.BuyerRecommendSellerListReq) (res *shop.BuyerRecommendSellerListRes, err error) {
	input := model.SearchStoreListInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	result, errSrv := service.StoreBase().GetRecommendedSellerList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}

// ListRecommendBuyer 推荐采购商列表
func (c *cBuyerShop) ListRecommendBuyer(ctx context.Context, req *shop.BuyerRecommendBuyerListReq) (res *shop.BuyerRecommendBuyerListRes, err error) {
	input := model.SearchStoreListInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	result, errSrv := service.StoreBase().GetRecommendedBuyerList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}

// SellerInfo 供应商店铺信息
func (c *cBuyerShop) SellerInfo(ctx context.Context, req *shop.BuyerSellerInfoReq) (res *shop.BuyerSellerInfoRes, err error) {

	result, errSrv := service.StoreBase().GetSellerInfoForBuyer(ctx, req.StoreId)
	if errSrv != nil {
		return nil, errSrv
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}

// BuyerInfo 采购商信息
func (c *cBuyerShop) BuyerInfo(ctx context.Context, req *shop.BuyerBuyerInfoReq) (res *shop.BuyerBuyerInfoRes, err error) {

	result, errSrv := service.StoreBase().GetBuyerInfoForBuyer(ctx, req.StoreId)
	if errSrv != nil {
		return nil, errSrv
	}

	if errScan2 := gconv.Scan(result, &res); errScan2 != nil {
		return nil, errScan2
	}

	return
}
