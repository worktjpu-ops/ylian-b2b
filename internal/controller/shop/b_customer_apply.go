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
	BuyerCustomerApply = cBuyerCustomerApply{}
)

type cBuyerCustomerApply struct{}

func (c *cBuyerCustomerApply) List(ctx context.Context, req *shop.BuyerCustomerApplySellerListReq) (res *shop.BuyerCustomerApplySellerListRes, err error) {
	input := model.BuyerCustomerApplyListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.StoreCustomerApply().GetListForBuyer(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

func (c *cBuyerCustomerApply) Apply(ctx context.Context, req *shop.BuyerCustomerApplyApplyReq) (res *shop.BuyerCustomerApplyApplyRes, err error) {
	input := do.StoreCustomerApply{}
	input.StoreId = req.StoreId
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)
	input.BuyerId = service.BizCtx().GetUserId(ctx)
	input.ApplyType = consts.ApplyTypeB2S
	input.ApplyState = consts.ApplyStateApply

	var _, errAdd = service.StoreCustomerApply().Add(ctx, &input)

	if errAdd != nil {
		return nil, errAdd
	}

	return
}

func (c *cBuyerCustomerApply) Audit(ctx context.Context, req *shop.BuyerCustomerApplyAuditReq) (res *shop.BuyerCustomerApplyAuditRes, err error) {
	input := entity.StoreCustomerApply{}
	input.ApplyId = req.ApplyId
	input.ApplyState = req.ApplyState
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)
	input.BuyerId = service.BizCtx().GetUserId(ctx)

	var errEdit = service.StoreCustomerApply().BuyerAudit(ctx, &input)

	if errEdit != nil {
		return nil, errEdit
	}

	return
}
