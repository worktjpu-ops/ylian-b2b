package stock

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerStock = cSellerStock{}
)

type cSellerStock struct{}

func (c *cSellerStock) List(ctx context.Context, req *stock.SellerStockReq) (res *stock.SellerStockRes, err error) {
	in := &model.StockListInput{
		BaseList: ml.BaseList{Sidx: "item_id"},
		Where: &do.WarehouseItem{
			StoreId: service.BizCtx().GetStoreId(ctx),
		},
	}
	err = gconv.Scan(req, &in)
	if len(req.WarehouseId) > 0 {
		in.Where.WarehouseId = req.WarehouseId
	}
	if req.CategoryId > 0 {
		in.Where.CategoryId = req.CategoryId
	}
	if len(req.ProductId) > 0 {
		in.Where.ProductId = req.ProductId
	}
	if err != nil {
		return nil, err
	}
	out, err := service.Stock().List(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStockRes)(out)
	return res, err
}
