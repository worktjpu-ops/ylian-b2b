package stock

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerSupplier = cSellerSupplier{}
)

type cSellerSupplier struct{}

func (c *cSellerSupplier) List(ctx context.Context, req *stock.SellerSupplierListReq) (res *stock.SellerSupplierListRes, err error) {
	input := model.SupplierListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.Supplier().GetSupplierList(ctx, &input)

	if errList != nil {
		return nil, errList
	}
	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

func (c *cSellerSupplier) Add(ctx context.Context, req *stock.SellerSupplierAddReq) (res *stock.SellerSupplierAddRes, err error) {
	input := model.SupplierCreateInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.UserId = service.BizCtx().GetUserId(ctx)
	supplierId, errSrv := service.Supplier().AddSupplier(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &stock.SellerSupplierAddRes{SupplierId: supplierId}
	return res, nil
}

func (c *cSellerSupplier) Edit(ctx context.Context, req *stock.SellerSupplierEditReq) (res *stock.SellerSupplierEditRes, err error) {
	input := model.SupplierEditInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.UserId = service.BizCtx().GetUserId(ctx)
	errSrv := service.Supplier().EditSupplier(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &stock.SellerSupplierEditRes{}
	return res, nil
}

func (c *cSellerSupplier) GetOne(ctx context.Context, req *stock.SellerSupplierGetOneReq) (res *stock.SellerSupplierGetOneRes, err error) {
	var result, errSrv = service.Supplier().GetSupplierBySupplierId(ctx, req.SupplierId)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*stock.SellerSupplierGetOneRes)(result)
	return res, nil
}
