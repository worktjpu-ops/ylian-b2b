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
	SellerPickReturn = cSellerPickReturn{}
)

type cSellerPickReturn struct{}

func (c *cSellerPickReturn) List(ctx context.Context, req *trade.SellerPickReturnListReq) (res *trade.SellerPickReturnListRes, err error) {
	input := model.PickReturnListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	result, errSrv := service.PickReturn().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*trade.SellerPickReturnListRes)(result)
	return res, nil
}

func (c *cSellerPickReturn) Detail(ctx context.Context, req *trade.SellerPickReturnDetailReq) (res *trade.SellerPickReturnDetailRes, err error) {

	result, errSrv := service.PickReturn().GetDetail(ctx, req.PickReturnId)

	if errSrv != nil {
		return nil, errSrv
	}
	res = (*trade.SellerPickReturnDetailRes)(result)
	return res, nil
}

// Add 新增
func (c *cSellerPickReturn) Add(ctx context.Context, req *trade.SellerPickReturnAddReq) (res *trade.SellerPickReturnEditRes, err error) {
	input := model.PickReturnAddInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	id, errSrv := service.PickReturn().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnEditRes{
		PickReturnId: id,
	}

	return res, nil
}

// Edit 编辑
func (c *cSellerPickReturn) Edit(ctx context.Context, req *trade.SellerPickReturnEditReq) (res *trade.SellerPickReturnEditRes, err error) {
	input := model.PickReturnAddInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.SellerId = service.BizCtx().GetUserId(ctx)
	errSrv := service.PickReturn().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnEditRes{
		PickReturnId: req.PickReturnId,
	}

	return res, nil
}

// Audit 编辑
func (c *cSellerPickReturn) Audit(ctx context.Context, req *trade.SellerPickReturnAuditReq) (res *trade.SellerPickReturnAuditRes, err error) {
	res = &trade.SellerPickReturnAuditRes{
		Err:          make(map[string]string),
		PickReturnId: make([]string, 0),
	}
	for _, id := range req.Ids {
		errSrv := service.PickReturn().Audit(ctx, id, req.State, req.Reason)

		if errSrv != nil {
			res.Err[id] = errSrv.Error()
		} else {
			res.PickReturnId = append(res.PickReturnId, id)
		}
	}

	if len(res.PickReturnId) == 0 {
		err = gerror.New("未更改到符合条件的售后单！")
	}

	return res, nil
}

// Remove 删除
func (c *cSellerPickReturn) Remove(ctx context.Context, req *trade.SellerPickReturnRemoveReq) (res *trade.SellerPickReturnRemoveRes, err error) {
	_, errSrv := service.PickReturn().Remove(ctx, req.Ids)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnRemoveRes{}

	return res, nil
}

func (c *cSellerPickReturn) ReBack(ctx context.Context, req *trade.SellerPickReturnReBackReq) (res *trade.SellerPickReturnAuditRes, err error) {

	errSrv := service.PickReturn().Reback(ctx, req.PickReturnId, req.Reason)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnAuditRes{}

	return res, nil
}
func (c *cSellerPickReturn) StockReturn(ctx context.Context, req *trade.SellerPickReturnStockReturnReq) (res *trade.SellerPickReturnAuditRes, err error) {
	errSrv := service.PickReturn().StockReturn(ctx, req.PickReturnId, req.WarehouseId)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnAuditRes{}

	return res, nil
}
func (c *cSellerPickReturn) PayReturn(ctx context.Context, req *trade.SellerPickReturnPayReq) (res *trade.SellerPickReturnAuditRes, err error) {
	input := &model.PickReturnPayInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	errSrv := service.PickReturn().PayReturn(ctx, input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnAuditRes{}

	return res, nil
}
