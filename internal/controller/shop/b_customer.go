package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerCustomer = cBuyerCustomer{}
)

type cBuyerCustomer struct{}

func (c *cBuyerCustomer) List(ctx context.Context, req *shop.BuyerCustomerListReq) (res *shop.BuyerCustomerListRes, err error) {
	input := model.BuyerCustomerListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreCustomer().GetListForBuyer(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}
