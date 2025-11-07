package shop

import (
	"context"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerFavoritesProduct = cBuyerFavoritesProduct{}
)

type cBuyerFavoritesProduct struct{}

// Add	添加商品收藏
func (c *cBuyerFavoritesProduct) Add(ctx context.Context, req *shop.BuyerFavoritesProductAddReq) (res *shop.BuyerFavoritesProductAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	user := service.BizCtx().GetUser(ctx)

	input := model.StoreFavoritesProductAddInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	for i := range input.ProductList {
		input.ProductList[i].StoreId = user.StoreId
	}

	var errSrv = service.StoreFavoritesProduct().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerFavoritesProductAddRes{}

	return
}

// Remove 删除商品收藏
func (c *cBuyerFavoritesProduct) Remove(ctx context.Context, req *shop.BuyerFavoritesProductRemoveReq) (res *shop.BuyerFavoritesProductRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	res = &shop.BuyerFavoritesProductRemoveRes{}

	user := service.BizCtx().GetUser(ctx)
	var errSrv = service.StoreFavoritesProduct().Remove(ctx, user.StoreId, req.ProductIds)

	if errSrv != nil {
		return nil, errSrv
	}

	return
}

// List 商品收藏列表
func (c *cBuyerFavoritesProduct) List(ctx context.Context, req *shop.BuyerFavoritesProductListReq) (res *shop.BuyerFavoritesProductListRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	input := model.StoreFavoritesProductListInput{
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_DESC,
			Sidx: dao.StoreFavoritesProduct.Columns().UpdatedAt,
		},
		Where: do.StoreFavoritesProduct{StoreId: user.StoreId},
	}

	var result, errSrv = service.StoreFavoritesProduct().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// ListExtra 商品收藏列表(含详细SPU、SKU相关信息)
func (c *cBuyerFavoritesProduct) ListExtra(ctx context.Context, req *shop.BuyerFavoritesProductListExtraReq) (res *shop.BuyerFavoritesProductListExtraRes, err error) {
	inputSpuList := model.BuyerSpuListInput{}

	if errScan := gconv.Scan(req, &inputSpuList); errScan != nil {
		return nil, errScan
	}
	inputSpuList.Sort = ml.ORDER_BY_DESC
	inputSpuList.Sidx = dao.StoreFavoritesProduct.Columns().UpdatedAt
	inputSpuList.Search = req.Search
	inputSpuList.BuyerStoreId = service.BizCtx().GetStoreId(ctx)
	inputSpuList.IsFilerFavoritesProduct = true

	var result, errSrv = service.BuyerProduct().GetSpuList(ctx, &inputSpuList)

	if errSrv != nil {
		err = errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}
