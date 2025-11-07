package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerStoreConfig = cSellerStoreConfig{}
)

type cSellerStoreConfig struct{}

func (c *cSellerStoreConfig) MyPaymentType(ctx context.Context, _ *shop.SellerPaymentTypeReq) (res *shop.SellerPaymentTypeRes, err error) {
	var result, errPayment = service.StoreConfig().MyPaymentType(ctx, service.BizCtx().GetStoreId(ctx))
	if errPayment != nil {
		return nil, errPayment
	}
	return (*shop.SellerPaymentTypeRes)(result), nil
}

func (c *cSellerStoreConfig) PayAfterDelivery(ctx context.Context, req *shop.SellerPayAfterDeliveryReq) (res *shop.SellerPayAfterDeliveryRes, err error) {
	in := &model.StoreUpdateIsEnablePayInput{}
	err = gconv.Scan(req, &in)
	if err != nil {
		return nil, err
	}
	in.StoreId = service.BizCtx().GetStoreId(ctx)
	err = service.StoreConfig().UpdateIsEnablePay(ctx, in)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

func (c *cSellerStoreConfig) SettlementType(ctx context.Context, req *shop.SellerSettlementTypeReq) (res *shop.SellerSettlementTypeRes, err error) {
	in := &model.StoreConfigInput{
		CustomerStoreId: req.BuyerStoreId,
	}
	in.MyStoreId = service.BizCtx().GetStoreId(ctx)

	var result, errPayment = service.StoreConfig().GetSettlementType(ctx, in)
	if errPayment != nil {
		return nil, errPayment
	}
	return (*shop.SellerSettlementTypeRes)(&result), nil
}
