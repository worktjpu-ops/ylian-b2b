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
	SellerProductUnit = cSellerProductUnit{}
)

type cSellerProductUnit struct{}

func (c *cSellerProductUnit) List(ctx context.Context, req *pt.SellerPtUnitListReq) (res *pt.SellerPtUnitListRes, err error) {
	input := &model.SellerPtUnitInput{}
	if err := gconv.Scan(req, input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errSrv = service.ProductUnit().GetListForSeller(ctx, input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*pt.SellerPtUnitListRes)(result)

	return
}

// Add 新增规格项
func (c *cSellerProductUnit) Add(ctx context.Context, req *pt.SellerPtUnitAddReq) (res *pt.SellerPtUnitEditRes, err error) {
	input := do.ProductUnit{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	units, errFind := service.ProductUnit().Find(ctx, &do.ProductUnitListInput{
		Where: do.ProductUnit{
			UnitName: req.UnitName,
			StoreId:  input.StoreId,
		},
	})
	if errFind != nil {
		return nil, errFind
	}
	if len(units) > 0 {
		res = (*pt.SellerPtUnitEditRes)(units[0])
		return res, nil
	}

	var id, errSrv = service.ProductUnit().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	item, errGet := service.ProductUnit().Get(ctx, id)
	if errGet != nil {
		return nil, errGet
	}
	res = (*pt.SellerPtUnitEditRes)(item)

	return
}

// Edit 编辑规格项
func (c *cSellerProductUnit) Edit(ctx context.Context, req *pt.SellerPtUnitEditReq) (res *pt.SellerPtUnitEditRes, err error) {

	input := do.ProductUnit{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var _, errSrv = service.ProductUnit().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	item, errGet := service.ProductUnit().Get(ctx, req.UnitId)
	if errGet != nil {
		return nil, errGet
	}
	res = (*pt.SellerPtUnitEditRes)(item)
	return
}

// Remove 删除规格项
func (c *cSellerProductUnit) Remove(ctx context.Context, req *pt.SellerPtUnitRemoveReq) (res *pt.SellerPtUnitRemoveRes, err error) {

	var _, errSrv = service.ProductUnit().Remove(ctx, req.Ids, service.BizCtx().GetStoreId(ctx))

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtUnitRemoveRes{}

	return res, nil
}
func (c *cSellerProductUnit) Enable(ctx context.Context, req *pt.SellerPtUnitEnableReq) (res *pt.SellerPtUnitRemoveRes, err error) {

	var errSrv = service.ProductUnit().Enable(ctx, req.Ids, req.Enable)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &pt.SellerPtUnitRemoveRes{}

	return res, nil
}
