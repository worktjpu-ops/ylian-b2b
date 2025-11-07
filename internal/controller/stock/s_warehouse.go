package stock

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerWarehouse = cSellerWarehouse{}
)

type cSellerWarehouse struct{}

func (c *cSellerWarehouse) List(ctx context.Context, req *stock.SellerWarehouseListReq) (res *stock.SellerWarehouseListRes, err error) {
	input := model.WarehouseBaseListInput{BaseList: ml.BaseList{Sidx: "created_at", Sort: "desc"}}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.Warehouse().GetWarehouseList(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return res, nil
}

func (c *cSellerWarehouse) Add(ctx context.Context, req *stock.SellerWarehouseAddReq) (res *stock.SellerWarehouseAddRes, err error) {
	input := model.WarehouseCreateInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	warehouseId, errSrv := service.Warehouse().AddWarehouse(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &stock.SellerWarehouseAddRes{WarehouseId: warehouseId}
	return res, nil
}

func (c *cSellerWarehouse) Edit(ctx context.Context, req *stock.SellerWarehouseEditReq) (res *stock.SellerWarehouseEditRes, err error) {
	input := model.WarehouseEditInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	errSrv := service.Warehouse().EditWarehouse(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	res = &stock.SellerWarehouseEditRes{}
	return res, nil
}

func (c *cSellerWarehouse) GetOne(ctx context.Context, req *stock.SellerWarehouseGetOneReq) (res *stock.SellerWarehouseGetOneRes, err error) {
	var result, errSrv = service.Warehouse().GetWarehouseById(ctx, req.Id)
	if errSrv != nil {
		return nil, errSrv
	}
	res = (*stock.SellerWarehouseGetOneRes)(result)
	return res, nil
}

func (c *cSellerWarehouse) EditEnable(ctx context.Context, req *stock.SellerWarehouseEditEnableReq) (res *stock.SellerWarehouseEditEnableRes, err error) {
	input := model.WarehouseEditEnableInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	errSrv := service.Warehouse().EditWarehouseEnable(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	return &stock.SellerWarehouseEditEnableRes{}, nil
}
