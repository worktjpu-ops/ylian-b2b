package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerMemberPrice = cSellerMemberPrice{}
)

type cSellerMemberPrice struct{}

func (c *cSellerMemberPrice) List(ctx context.Context, req *shop.SellerMemberPriceListReq) (res *shop.SellerMemberPriceListRes, err error) {
	input := model.SellerMemberPriceListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreMemberPrice().GetListByTagForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	res = (*shop.SellerMemberPriceListRes)(result)

	return
}

func (c *cSellerMemberPrice) Add(ctx context.Context, req *shop.SellerMemberPriceAddReq) (res *shop.SellerMemberPriceAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	input := make([]*model.MemberPriceSave, 0)

	if errScan := gconv.Scan(req.Items, &input); errScan != nil {
		return nil, errScan
	}
	for i := range input {
		input[i].StoreId = service.BizCtx().GetStoreId(ctx)
	}

	var errAdd = service.StoreMemberPrice().SaveForSeller(ctx, input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerMemberPriceAddRes{}
	return res, nil
}

func (c *cSellerMemberPrice) Remove(ctx context.Context, req *shop.SellerMemberPriceRemoveReq) (res *shop.SellerMemberPriceRemoveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := make([]*model.MemberPriceKey, 0)
	if errScan := gconv.Scan(req.Ids, &input); errScan != nil {
		return nil, errScan
	}

	for i := range input {
		input[i].StoreId = service.BizCtx().GetStoreId(ctx)
	}
	var errRemove = service.StoreMemberPrice().RemoveForSeller(ctx, input)

	if errRemove != nil {
		return nil, errRemove
	}

	res = &shop.SellerMemberPriceRemoveRes{}

	return res, nil
}
