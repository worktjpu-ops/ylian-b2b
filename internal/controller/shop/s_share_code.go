package shop

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerShareCode = cSellerShareCode{}
)

type cSellerShareCode struct{}

// Add 分享码生成
func (c *cSellerShareCode) Add(ctx context.Context, req *shop.SellerShareCodeAddReq) (res *shop.SellerShareCodeAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	input := do.StoreShareCode{}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.Code = service.StoreShareCode().GenCode(ctx)

	var _, errDetail = service.StoreShareCode().Add(ctx, &input)

	if errDetail != nil {
		return nil, errDetail
	}

	res = new(shop.SellerShareCodeAddRes)

	r := g.RequestFromCtx(ctx)

	host := global.BuyerDomain
	res.ShareLink = fmt.Sprintf("%s://%s/b/v1/share?code=%s", r.GetSchema(), host, input.Code)

	return res, nil
}
