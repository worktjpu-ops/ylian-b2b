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
	SellerProductSpecItem = cSellerProductSpecItem{}
)

type cSellerProductSpecItem struct{}

func (c *cSellerProductSpecItem) List(ctx context.Context, req *pt.SellerPtSpecItemListReq) (res *pt.SellerPtSpecItemListRes, err error) {
	input := &model.SellerPtSpecItemInput{}
	if err := gconv.Scan(req, input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.ProductSpecItem().GetListForSeller(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*pt.SellerPtSpecItemListRes)(result)

	return
}

// Add 新增规格项
func (c *cSellerProductSpecItem) Add(ctx context.Context, req *pt.SellerPtSpecItemAddReq) (res *pt.SellerPtSpecItemEditRes, err error) {
	input := do.ProductSpecItem{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var id, errSrv = service.ProductSpecItem().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	item, errGet := service.ProductSpecItem().Get(ctx, id)
	if errGet != nil {
		return nil, errGet
	}
	res = (*pt.SellerPtSpecItemEditRes)(item)

	return
}

// Edit 编辑规格项
func (c *cSellerProductSpecItem) Edit(ctx context.Context, req *pt.SellerPtSpecItemEditReq) (res *pt.SellerPtSpecItemEditRes, err error) {

	input := do.ProductSpecItem{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var _, errSrv = service.ProductSpecItem().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	item, errGet := service.ProductSpecItem().Get(ctx, req.SpecItemId)
	if errGet != nil {
		return nil, errGet
	}
	res = (*pt.SellerPtSpecItemEditRes)(item)
	return
}

// Remove 删除规格项
func (c *cSellerProductSpecItem) Remove(ctx context.Context, req *pt.SellerPtSpecItemRemoveReq) (res *pt.SellerPtSpecItemRemoveRes, err error) {

	var _, errSrv = service.ProductSpecItem().Remove(ctx, req.Ids, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtSpecItemRemoveRes{}

	return res, nil
}
