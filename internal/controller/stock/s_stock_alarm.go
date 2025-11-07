package stock

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/stock"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerStockAlarm = cSellerStockAlarm{}
)

type cSellerStockAlarm struct{}

func (c *cSellerStockAlarm) List(ctx context.Context, req *stock.SellerStockAlarmReq) (res *stock.SellerStockAlarmRes, err error) {
	in := &model.StockAlarmListInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}

	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}

	out, err := service.Stock().AlarmList(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStockAlarmRes)(out)
	return res, err
}

func (c *cSellerStockAlarm) EditAlertQuantity(ctx context.Context, req *stock.SellerStockAlarmEditQuantityReq) (res *stock.SellerStockAlarmEditQuantityRes, err error) {
	in := &model.StockAlarmEditQuantityInput{
		StoreId: service.BizCtx().GetStoreId(ctx),
	}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	out, err := service.Stock().EditAlertQuantity(ctx, in)
	if err != nil {
		return nil, err
	}
	res = (*stock.SellerStockAlarmEditQuantityRes)(out)
	return res, err
}
