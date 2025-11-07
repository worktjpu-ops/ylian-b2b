package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerShop = cSellerShop{}
)

type cSellerShop struct{}

func (c *cSellerShop) ListSearchBuyer(ctx context.Context, req *shop.SellerSearchBuyerListReq) (res *shop.SellerSearchBuyerListRes, err error) {
	input := model.GlobalCoStoreInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	result, errSrv := service.StoreBase().GetCoBuyerOfSellerList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.SellerSearchBuyerListRes)(result)

	return
}

// ListSearchSeller 搜索供应商列表
func (c *cSellerShop) ListSearchSeller(ctx context.Context, req *shop.SellerSearchSellerListReq) (res *shop.SellerSearchSellerListRes, err error) {
	input := model.GlobalStoreInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}
	input.StoreType = []model.StoreTypeEnum{consts.StoreTypeSeller}
	input.NotInStoreId = []uint{service.BizCtx().GetStoreId(ctx)}

	result, errSrv := service.StoreBase().GetGlobalStoreList(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.SellerSearchSellerListRes)(result)

	return
}
