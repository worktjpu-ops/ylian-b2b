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
	SellerTransportType = cSellerTransportType{}
)

type cSellerTransportType struct{}

// =================== 管理端使用 =========================

func (c *cSellerTransportType) List(ctx context.Context, req *shop.SellerTransportTypeListReq) (res *shop.SellerTransportTypeListRes, err error) {
	input := do.StoreTransportTypeListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	var result, error = service.StoreTransportType().List(ctx, &input)

	if error != nil {
		return nil, error
	}

	gconv.Scan(result, &res)

	return
}

// Add 新增菜单
func (c *cSellerTransportType) Add(ctx context.Context, req *shop.SellerTransportTypeAddReq) (res *shop.SellerTransportTypeEditRes, err error) {

	input := do.StoreTransportType{}
	gconv.Scan(req, &input)

	var result, error = service.StoreTransportType().Add(ctx, &input)
	//var result, error = service.StoreTransportType().Edit(ctx, req)

	if error != nil {
		return nil, error
	}

	res = &shop.SellerTransportTypeEditRes{
		TransportTypeId: result,
	}

	return
}

// Edit 编辑菜单
func (c *cSellerTransportType) Edit(ctx context.Context, req *shop.SellerTransportTypeEditReq) (res *shop.SellerTransportTypeEditRes, err error) {

	input := do.StoreTransportType{}
	gconv.Scan(req, &input)

	var result, error = service.StoreTransportType().Edit(ctx, &input)
	//var result, error = service.StoreTransportType().Edit(ctx, req)

	if error != nil {
		return nil, error
	}

	res = &shop.SellerTransportTypeEditRes{
		TransportTypeId: result,
	}

	return
}

// Remove 删除菜单
func (c *cSellerTransportType) Remove(ctx context.Context, req *shop.SellerTransportTypeRemoveReq) (res *shop.SellerTransportTypeRemoveRes, err error) {

	var _, error = service.StoreTransportType().Remove(ctx, req.TransportTypeId)

	/*
		input := do.StoreTransportType{}
		input.StoreTransportTypeTime = gtime.Now()
		input.StoreTransportTypeId = req.StoreTransportTypeId[0]
		input.StoreTransportTypeSort = 0

		var _, error = service.StoreTransportType().Edit(ctx, &input)
	*/

	if error != nil {
		return nil, error
	}

	res = &shop.SellerTransportTypeRemoveRes{}

	return
}
