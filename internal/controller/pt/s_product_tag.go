package pt

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerProductTag = cSellerProductTag{}
)

type cSellerProductTag struct{}

func (c *cSellerProductTag) List(ctx context.Context, req *pt.SellerPtTagListReq) (res *pt.SellerPtTagListRes, err error) {
	input := model.SellerPtTagInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.ProductTag().GetListForSeller(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*pt.SellerPtTagListRes)(result)

	return
}

// Add 新增菜单
func (c *cSellerProductTag) Add(ctx context.Context, req *pt.SellerPtTagAddReq) (res *pt.SellerPtTagEditRes, err error) {
	input := do.ProductTag{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var _, errSrv = service.ProductTag().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtTagEditRes{}

	return res, nil
}

// Edit 编辑菜单
func (c *cSellerProductTag) Edit(ctx context.Context, req *pt.SellerPtTagEditReq) (res *pt.SellerPtTagEditRes, err error) {

	input := do.ProductTag{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var _, errSrv = service.ProductTag().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtTagEditRes{}

	return res, nil
}

// Remove 删除菜单
func (c *cSellerProductTag) Remove(ctx context.Context, req *pt.SellerPtTagRemoveReq) (res *pt.SellerPtTagRemoveRes, err error) {

	var _, errSrv = service.ProductTag().Remove(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtTagRemoveRes{}

	return res, nil
}

func (c *cSellerProductTag) Enable(ctx context.Context, req *pt.SellerPtTagEnableReq) (res *pt.SellerPtTagRemoveRes, err error) {

	var errSrv = service.ProductTag().Enable(ctx, req.Ids, req.Enable)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtTagRemoveRes{}

	return res, nil
}
