package shop

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	YFee = cYFee{}
)

type cYFee struct{}

func (c *cYFee) Add(ctx context.Context, req *shop.YFeeConfigAddReq) (res *shop.YFeeConfigAddRes, err error) {
	input := model.FeeSrvAddInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var errAdd = service.StoreFee().Add(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}

	return res, nil
}
func (c *cYFee) State(ctx context.Context, req *shop.YFeeStateReq) (res *shop.YFeeStateRes, err error) {
	var errAdd = service.StoreFee().UpdateState(ctx, req.FeeId, req.State)
	if errAdd != nil {
		return nil, errAdd
	}

	return res, nil
}
func (c *cYFee) StoreFeeList(ctx context.Context, req *shop.YStoreFeeListReq) (res *shop.YStoreFeeListRes, err error) {
	input := model.StoreFeeListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errList = service.StoreFee().GetStoreFeeList(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	res = (*shop.YStoreFeeListRes)(result)

	return res, nil
}

func (c *cYFee) FeeSrvList(ctx context.Context, req *shop.YFeeSrvListReq) (res *shop.YFeeSrvListRes, err error) {
	input := model.StoreFeeSrvListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errList = service.StoreFee().GetStoreFeeSrvList(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	res = (*shop.YFeeSrvListRes)(result)

	return res, nil
}

func (c *cYFee) GetStoreFee(ctx context.Context, req *shop.YFeeConfigDetailReq) (res *shop.YFeeConfigDetailRes, err error) {
	var result, errList = service.StoreFee().GetStoreFee(ctx, req.StoreId)
	if errList != nil {
		return nil, errList
	}
	res = (*shop.YFeeConfigDetailRes)(result)

	return res, nil
}
