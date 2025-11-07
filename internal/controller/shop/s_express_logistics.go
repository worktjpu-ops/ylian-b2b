package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerExpressLogistics = cSellerExpressLogistics{}
)

type cSellerExpressLogistics struct{}

// =================== 管理端使用 =========================

func (c *cSellerExpressLogistics) List(ctx context.Context, req *shop.SellerExpressLogisticsListReq) (res *shop.SellerExpressLogisticsListRes, err error) {
	input := do.StoreExpressLogisticsListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	var result, error = service.StoreExpressLogistics().List(ctx, &input)

	if error != nil {
		return nil, error
	}

	gconv.Scan(result, &res)

	return
}

// Add 新增菜单
func (c *cSellerExpressLogistics) Add(ctx context.Context, req *shop.SellerExpressLogisticsAddReq) (res *shop.SellerExpressLogisticsEditRes, err error) {

	input := do.StoreExpressLogistics{}
	gconv.Scan(req, &input)

	var result, error = service.StoreExpressLogistics().Add(ctx, &input)
	//var result, error = service.StoreExpressLogistics().Edit(ctx, req)

	if error != nil {
		return nil, error
	}

	res = &shop.SellerExpressLogisticsEditRes{
		LogisticsId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cSellerExpressLogistics) Edit(ctx context.Context, req *shop.SellerExpressLogisticsEditReq) (res *shop.SellerExpressLogisticsEditRes, err error) {

	input := do.StoreExpressLogistics{}
	gconv.Scan(req, &input)

	var result, error = service.StoreExpressLogistics().Edit(ctx, &input)
	//var result, error = service.StoreExpressLogistics().Edit(ctx, req)

	if error != nil {
		return nil, error
	}

	res = &shop.SellerExpressLogisticsEditRes{
		LogisticsId: result,
	}

	return
}

// Remove 删除菜单
func (c *cSellerExpressLogistics) Remove(ctx context.Context, req *shop.SellerExpressLogisticsRemoveReq) (res *shop.SellerExpressLogisticsRemoveRes, err error) {

	var _, error = service.StoreExpressLogistics().Remove(ctx, req.LogisticsId)

	/*
		input := do.StoreExpressLogistics{}
		input.StoreExpressLogisticsTime = gtime.Now()
		input.StoreExpressLogisticsId = req.StoreExpressLogisticsId[0]
		input.StoreExpressLogisticsSort = 0

		var _, error = service.StoreExpressLogistics().Edit(ctx, &input)
	*/

	if error != nil {
		return nil, error
	}

	res = &shop.SellerExpressLogisticsRemoveRes{}

	return
}
