package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

var (
	SellerCustomerApply = cSellerCustomerApply{}
)

type cSellerCustomerApply struct{}

func (c *cSellerCustomerApply) List(ctx context.Context, req *shop.SellerCustomerApplyListReq) (res *shop.SellerCustomerApplyListRes, err error) {
	input := model.SellerCustomerApplyListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreCustomerApply().GetListForSeller(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cSellerCustomerApply) Apply(ctx context.Context, req *shop.SellerCustomerApplyReq) (res *shop.SellerCustomerApplyRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := do.StoreCustomerApply{}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.BuyerStoreId = req.BuyerStoreId
	input.ApplyType = consts.ApplyTypeS2B
	input.ApplyState = consts.ApplyStateApply

	var _, errAdd = service.StoreCustomerApply().Add(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	res = &shop.SellerCustomerApplyRes{}
	return res, nil
}

func (c *cSellerCustomerApply) Audit(ctx context.Context, req *shop.SellerCustomerApplyAuditReq) (res *shop.SellerCustomerApplyAuditRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := entity.StoreCustomerApply{}
	input.ApplyId = req.ApplyId
	input.ApplyState = req.ApplyState
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)

	var errEdit = service.StoreCustomerApply().SellerAudit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	res = &shop.SellerCustomerApplyAuditRes{}

	return res, nil
}
