package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerFavoritesSeller = cBuyerFavoritesSeller{}
)

type cBuyerFavoritesSeller struct{}

func (c *cBuyerFavoritesSeller) List(ctx context.Context, req *shop.FavoritesSellerListReq) (res *shop.FavoritesSellerListRes, err error) {
	input := model.SearchFavoritesListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = []uint{service.BizCtx().GetStoreId(ctx)}
	input.StoreType = service.BizCtx().GetStoreTpe(ctx)
	input.FStoreType = consts.StoreTypeSeller

	var result, errList = service.StoreBase().SearchFavoritesStore(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Add 新增收藏
func (c *cBuyerFavoritesSeller) Add(ctx context.Context, req *shop.FavoritesSellerAddReq) (res *shop.FavoritesSellerEditRes, err error) {
	if req.StoreId == service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.New("不能关注自己")
	}
	store, errGet := service.StoreBase().Get(ctx, req.StoreId)
	if errGet != nil {
		return nil, errGet
	}
	if store == nil {
		return nil, gerror.New("店铺不存在")
	}
	if store.StoreType != consts.StoreTypeSupplier {
		return nil, gerror.New("店铺类型错误")
	}
	input := do.StoreFavorites{
		FStoreId:   req.StoreId,
		FStoreType: consts.StoreTypeSupplier,
		UserId:     service.BizCtx().GetUserId(ctx),
		StoreId:    service.BizCtx().GetStoreId(ctx),
		StoreType:  service.BizCtx().GetStoreTpe(ctx),
	}

	var errAdd = service.StoreFavorites().Add(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.FavoritesSellerEditRes{}

	return
}

// Edit 编辑收藏
func (c *cBuyerFavoritesSeller) Edit(ctx context.Context, req *shop.FavoritesSellerEditReq) (res *shop.FavoritesSellerEditRes, err error) {
	if req.StoreId == service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.New("不能关注自己")
	}
	store, errGet := service.StoreBase().Get(ctx, req.StoreId)
	if errGet != nil {
		return nil, errGet
	}
	if store == nil {
		return nil, gerror.New("店铺不存在")
	}
	if store.StoreType != consts.StoreTypeSupplier {
		return nil, gerror.New("店铺类型错误")
	}

	input := do.StoreFavorites{
		FStoreId:   req.StoreId,
		FStoreType: consts.StoreTypeSupplier,
		UserId:     service.BizCtx().GetUserId(ctx),
		StoreId:    service.BizCtx().GetStoreId(ctx),
		StoreType:  service.BizCtx().GetStoreTpe(ctx),
	}

	var errAdd = service.StoreFavorites().Edit(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.FavoritesSellerEditRes{}

	return
}

// Remove 删除收藏
func (c *cBuyerFavoritesSeller) Remove(ctx context.Context, req *shop.FavoritesSellerRemoveReq) (res *shop.FavoritesSellerRemoveRes, err error) {
	input := &model.StoreFavoritesListInput{
		Where: do.StoreFavorites{
			FStoreType: consts.StoreTypeSupplier,
		},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreFavorites.Columns().FStoreId,
					Val:    req.Ids,
					Symbol: ml.IN,
				}, {
					Column: dao.StoreFavorites.Columns().StoreId,
					Val:    service.BizCtx().GetStoreId(ctx),
					Symbol: ml.IN,
				},
			},
		},
	}
	var errRemove = service.StoreFavorites().Remove(ctx, input)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.FavoritesSellerRemoveRes{}

	return
}
