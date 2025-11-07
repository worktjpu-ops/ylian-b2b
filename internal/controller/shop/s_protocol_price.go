package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerProtocolPrice = cSellerProtocolPrice{}
)

type cSellerProtocolPrice struct{}

func (c *cSellerProtocolPrice) H5List(ctx context.Context, req *shop.SellerH5ProtocolPriceListReq) (res *shop.SellerH5ProtocolPriceListRes, err error) {
	input := model.SellerProtocolPriceListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreProtocolPrice().GetH5ListForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	res = (*shop.SellerH5ProtocolPriceListRes)(result)

	return
}
func (c *cSellerProtocolPrice) PcList(ctx context.Context, req *shop.SellerPcProtocolPriceListReq) (res *shop.SellerPcProtocolPriceListRes, err error) {
	input := model.SellerProtocolPriceListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreProtocolPrice().GetPcListForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	res = (*shop.SellerPcProtocolPriceListRes)(result)

	return
}
func (c *cSellerProtocolPrice) Add(ctx context.Context, req *shop.SellerProtocolPriceAddReq) (res *shop.SellerProtocolPriceAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	input := make([]*model.ProtocolPriceSave, 0)

	if errScan := gconv.Scan(req.Items, &input); errScan != nil {
		return nil, errScan
	}
	for i := range input {
		input[i].StoreId = service.BizCtx().GetStoreId(ctx)
	}

	var errAdd = service.StoreProtocolPrice().AddForSeller(ctx, input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerProtocolPriceAddRes{}
	return res, nil
}

func (c *cSellerProtocolPrice) Edit(ctx context.Context, req *shop.SellerProtocolPriceEditReq) (res *shop.SellerProtocolPriceAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := make([]*model.ProtocolPriceSave, 0)

	if errScan := gconv.Scan(req.Items, &input); errScan != nil {
		return nil, errScan
	}
	for i := range input {
		input[i].StoreId = service.BizCtx().GetStoreId(ctx)
	}

	var errAdd = service.StoreProtocolPrice().EditForSeller(ctx, input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerProtocolPriceAddRes{}
	return res, nil
}

func (c *cSellerProtocolPrice) Remove(ctx context.Context, req *shop.SellerProtocolPriceRemoveReq) (res *shop.SellerProtocolPriceRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := make([]*model.ProtocolPriceKey, 0)
	if errScan := gconv.Scan(req.Ids, &input); errScan != nil {
		return nil, errScan
	}

	for i := range input {
		input[i].StoreId = service.BizCtx().GetStoreId(ctx)
	}
	var errRemove = service.StoreProtocolPrice().RemoveForSeller(ctx, input)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerProtocolPriceRemoveRes{}

	return res, nil
}
