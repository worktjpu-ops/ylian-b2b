package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerFavoritesItem = cBuyerFavoritesItem{}
)

type cBuyerFavoritesItem struct{}

func (c *cBuyerFavoritesItem) List(ctx context.Context, req *shop.FavoritesItemListReq) (res *shop.FavoritesItemListRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	req.UserId = userId

	input := do.UserFavoritesItemListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	var result, error = service.UserFavoritesItem().List(ctx, &input)

	if error != nil {
		return nil, error
	}

	gconv.Scan(result, &res)

	return
}

// Add 新增收藏
func (c *cBuyerFavoritesItem) Add(ctx context.Context, req *shop.FavoritesItemAddReq) (res *shop.FavoritesItemEditRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)

	input := do.UserFavoritesItem{}
	gconv.Scan(req, &input)

	input.UserId = userId

	var result, error = service.UserFavoritesItem().Add(ctx, &input)

	if error != nil {
		return nil, error
	}

	res = &shop.FavoritesItemEditRes{
		FavoritesItemId: uint(result),
	}

	return
}

// Edit 编辑收藏
func (c *cBuyerFavoritesItem) Edit(ctx context.Context, req *shop.FavoritesItemEditReq) (res *shop.FavoritesItemEditRes, err error) {
	input := do.UserFavoritesItem{}
	gconv.Scan(req, &input)

	return
}

// Remove 删除收藏
func (c *cBuyerFavoritesItem) Remove(ctx context.Context, req *shop.FavoritesItemRemoveReq) (res *shop.FavoritesItemRemoveRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)

	input := &do.UserFavoritesItemListInput{Where: do.UserFavoritesItem{UserId: userId, ItemId: req.ItemId}}

	if favoritesItem, err := service.UserFavoritesItem().FindOne(ctx, input); err != nil {
		return nil, err
	} else {
		if favoritesItem == nil {
			return nil, gerror.NewCode(code.AuthNoDataWPerm)
		}

		var _, error = service.UserFavoritesItem().Remove(ctx, favoritesItem.FavoritesItemId)

		if error != nil {
			return nil, error
		}
	}

	res = &shop.FavoritesItemRemoveRes{}

	return
}

// List 用户收藏列表
func (c *cBuyerFavoritesItem) Lists(ctx context.Context, req *shop.FavoritesItemListsReq) (res *shop.FavoritesItemListsRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	req.UserId = userId

	input := do.UserFavoritesItemListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	// 调用服务获取列表
	pageList, err := service.UserFavoritesItem().GetList(ctx, &input)

	if err != nil {
		return nil, err
	}

	gconv.Scan(pageList, &res)

	return
}
