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
	YFeeApply = cYFeeApply{}
)

type cYFeeApply struct{}

func (c *cYFeeApply) Apply(ctx context.Context, req *shop.YFeeApplyAddReq) (res *shop.YFeeApplyAddRes, err error) {
	input := model.FeeApplyAddInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.ApplyFrom = consts.FeeApplyFromY2Y
	input.AdminId = service.BizCtx().GetUserId(ctx)

	var id, errAdd = service.StoreFeeApply().Apply(ctx, &input)
	if errAdd != nil {
		return nil, errAdd
	}

	return &shop.YFeeApplyAddRes{ApplyId: id}, nil
}

func (c *cYFeeApply) List(ctx context.Context, req *shop.YFeeApplyListReq) (res *shop.YFeeApplyListRes, err error) {
	input := model.FeeApplyListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}

	var result, errList = service.StoreFeeApply().GetApplyList(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	res = (*shop.YFeeApplyListRes)(result)

	return res, nil
}

func (c *cYFeeApply) ApplyDetail(ctx context.Context, req *shop.YFeeApplyDetailReq) (res *shop.YFeeApplyDetailRes, err error) {

	var result, errSrv = service.StoreFeeApply().GetApplyDetail(ctx, req.ApplyId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*shop.YFeeApplyDetailRes)(result)

	return res, nil
}
func (c *cYFeeApply) FreeState(ctx context.Context, req *shop.YFeeApplyAuditReq) (res *shop.YFeeApplyAuditRes, err error) {
	var errSrv = service.StoreFeeApply().AuditApply(ctx, req.ApplyId, req.State)

	if errSrv != nil {
		return nil, errSrv
	}

	return res, nil
}
