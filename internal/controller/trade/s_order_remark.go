package trade

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

var (
	SellerOrderRemark = cSellerOrderRemark{}
)

type cSellerOrderRemark struct{}

func (c *cSellerOrderRemark) List(ctx context.Context, req *trade.SellerOrderRemarkListReq) (res *trade.SellerOrderRemarkListRes, err error) {
	input := model.OrderRemarkListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.ObjId = req.OrderId
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.NoteType = consts.NoteTypeOrderRemark

	var result, errSrv = service.OrderNote().GetRemarkList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.SellerOrderRemarkListRes)(result)
	return res, nil
}

// Add 新增
func (c *cSellerOrderRemark) Add(ctx context.Context, req *trade.SellerOrderRemarkAddReq) (res *trade.SellerOrderRemarkAddRes, err error) {
	input := do.OrderNote{}
	input.ObjId = req.OrderId
	input.Note = req.Remark
	user := service.BizCtx().GetUser(ctx)
	input.StoreId = user.StoreId
	input.UserId = user.UserId
	input.UserAccount = user.UserNickname
	input.NoteType = consts.NoteTypeOrderRemark

	var _, errSrv = service.OrderNote().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerOrderRemarkAddRes{}

	return res, nil
}

func (c *cSellerOrderRemark) Edit(ctx context.Context, req *trade.SellerOrderRemarkEditReq) (res *trade.SellerOrderRemarkAddRes, err error) {
	input := do.OrderNote{}
	input.Id = req.Id
	input.ObjId = req.OrderId
	input.Note = req.Remark
	user := service.BizCtx().GetUser(ctx)
	input.StoreId = user.StoreId
	input.UserId = user.UserId
	input.UserAccount = user.UserNickname
	input.NoteType = consts.NoteTypeOrderRemark

	var _, errSrv = service.OrderNote().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerOrderRemarkAddRes{}

	return res, nil
}
func (c *cSellerOrderRemark) RemoveRemark(ctx context.Context, req *trade.SellerOrderRemarkRemoveReq) (res *trade.SellerPickReturnRemarkAddRes, err error) {
	in := &do.OrderNoteListInput{
		Where: do.OrderNote{
			Id:       req.Ids,
			NoteType: consts.NoteTypePickReturn,
			StoreId:  service.BizCtx().GetStoreId(ctx),
			UserId:   service.BizCtx().GetUserId(ctx),
		},
	}
	var _, errSrv = service.OrderNote().Remove(ctx, in)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnRemarkAddRes{}

	return res, nil
}
