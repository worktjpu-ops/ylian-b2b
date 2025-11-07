package trade

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerOrderReturn = cSellerOrderReturn{}
)

type cSellerOrderReturn struct{}

// Detail 订单详情
func (c *cSellerOrderReturn) Detail(ctx context.Context, req *trade.OrderReturnDetailReq) (res *trade.OrderReturnDetailRes, err error) {

	var result, errSrv = service.SellerOrderReturn().GetDetail(ctx, service.BizCtx().GetStoreId(ctx), req.ReturnId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.OrderReturnDetailRes)(result)

	return res, nil
}

func (c *cSellerOrderReturn) List(ctx context.Context, req *trade.OrderReturnListReq) (res *trade.OrderReturnListRes, err error) {
	input := model.SellerReturnListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.SellerOrderReturn().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.OrderReturnListRes)(result)

	return
}

// EditState 编辑订单
func (c *cSellerOrderReturn) EditState(ctx context.Context, req *trade.OrderReturnEditStateReq) (res *trade.OrderReturnEditStateRes, err error) {
	in := &model.SellerReturnAuditInput{
		StoreId:       service.BizCtx().GetStoreId(ctx),
		ReturnId:      "",
		ReturnStateId: req.ReturnStateId,
		Remark:        req.Remark,
	}

	res = &trade.OrderReturnEditStateRes{
		Err:      make(map[string]string),
		ReturnId: make([]string, 0),
	}
	for _, id := range req.ReturnId {
		in.ReturnId = id
		var errSrv = service.SellerOrderReturn().EditState(ctx, in)

		if errSrv != nil {
			res.Err[id] = errSrv.Error()
		} else {
			res.ReturnId = append(res.ReturnId, id)
		}
	}

	if len(res.ReturnId) == 0 {
		err = gerror.New("未更改到符合条件的售后单！")
	}

	return res, nil
}

func (c *cSellerOrderReturn) AuditLog(ctx context.Context, req *trade.OrderReturnAuditLogReq) (res *trade.OrderReturnAuditLogRes, err error) {
	var result, errSrv = service.SellerOrderReturn().GetAuditLog(ctx, service.BizCtx().GetStoreId(ctx), req.ReturnId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.OrderReturnAuditLogRes)(result)

	return res, nil
}
