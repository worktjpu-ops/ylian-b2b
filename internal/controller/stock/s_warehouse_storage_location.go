package stock

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

func (c *cSellerWarehouse) EditStorageLocation(ctx context.Context, req *stock.SellerWarehouseEditStorageLocationReq,
) (res *stock.SellerWarehouseEditStorageLocationRes, err error) {
	input := model.WarehouseEditStorageLocationInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	errSrv := service.Warehouse().EditStorageLocation(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}
	return res, nil
}
