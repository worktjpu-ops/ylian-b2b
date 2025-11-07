package shop

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerCart = cBuyerCart{}
)

type cBuyerCart struct{}

// Add	添加采购清单
func (c *cBuyerCart) Add(ctx context.Context, req *shop.BuyerCartAddReq) (res *shop.BuyerCartAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	user := service.BizCtx().GetUser(ctx)

	input := model.StoreCartSaveInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	for i := range input.CartItems {
		input.CartItems[i].StoreId = user.StoreId
		input.CartItems[i].UserId = user.UserId
	}

	var errSrv = service.StoreCart().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerCartAddRes{}

	return
}

// Edit	添加采购清单
func (c *cBuyerCart) Edit(ctx context.Context, req *shop.BuyerCartEditReq) (res *shop.BuyerCartEditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	itemIds := make([]uint64, 0, len(req.CartItems))
	for _, v := range req.CartItems {
		itemIds = append(itemIds, v.ItemId)
	}
	if errCheck := c.check(ctx, itemIds); errCheck != nil {
		return nil, errCheck
	}

	user := service.BizCtx().GetUser(ctx)

	input := model.StoreCartSaveInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	for i := range input.CartItems {
		input.CartItems[i].StoreId = user.StoreId
		input.CartItems[i].UserId = user.UserId
	}

	var errSrv = service.StoreCart().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &shop.BuyerCartEditRes{}

	return
}

// Remove 删除采购清单
func (c *cBuyerCart) Remove(ctx context.Context, req *shop.BuyerCartRemoveReq) (res *shop.BuyerCartRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	res = &shop.BuyerCartRemoveRes{}

	if errCheck := c.check(ctx, req.ItemIds); errCheck != nil {
		return nil, errCheck
	}

	user := service.BizCtx().GetUser(ctx)
	var errSrv = service.StoreCart().Remove(ctx, user.StoreId, req.ItemIds)

	if errSrv != nil {
		return nil, errSrv
	}

	return
}

func (c *cBuyerCart) check(ctx context.Context, ids []uint64) error {
	in := model.StoreCartListInput{
		Where: do.StoreCartItem{StoreId: service.BizCtx().GetStoreId(ctx)},
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{
					Column: dao.StoreCartItem.Columns().ItemId,
					Val:    ids,
					Symbol: ml.IN,
				},
			},
		},
	}
	ret, errFind := dao.StoreCartItem.Find(ctx, &in)
	if errFind != nil {
		g.Log().Error(ctx, errFind, ret)
		return gerror.New("查询失败")
	}
	if len(ret) != len(ids) {
		return gerror.NewCode(code.AuthNoDataWPerm)
	}

	return nil
}

// List 采购清单列表
func (c *cBuyerCart) List(ctx context.Context, req *shop.BuyerCartListReq) (res *shop.BuyerCartListRes, err error) {
	input := model.StoreCartListInput{}

	var result, errSrv = service.StoreCart().List(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Prediction 采购清单预测
func (c *cBuyerCart) Prediction(ctx context.Context, req *shop.BuyerCartPredictionReq) (res *shop.BuyerCartPredictionRes, err error) {
	g.Log().Debug(ctx, req)
	input := model.StoreCartPredictionInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.StoreCart().Prediction(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Stat 采购清单统计
func (c *cBuyerCart) Stat(ctx context.Context, req *shop.BuyerCartStatReq) (res *shop.BuyerCartStatRes, err error) {
	g.Log().Debug(ctx, req)
	input := model.StoreCartPredictionInput{}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.StoreCart().Stat(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*shop.BuyerCartStatRes)(result)

	return
}
