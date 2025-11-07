package trade

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

func (c *cSellerPickReturn) ListRemark(ctx context.Context, req *trade.SellerPickReturnRemarkListReq) (res *trade.SellerPickReturnRemarkListRes, err error) {
	input := model.OrderRemarkListInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.ObjId = req.PickReturnId
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.NoteType = consts.NoteTypePickReturn

	var result, errSrv = service.OrderNote().GetRemarkList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.SellerPickReturnRemarkListRes)(result)
	return res, nil
}

func (c *cSellerPickReturn) AddRemark(ctx context.Context, req *trade.SellerPickReturnRemarkAddReq) (res *trade.SellerPickReturnRemarkAddRes, err error) {
	input := do.OrderNote{}
	input.ObjId = req.PickReturnId
	input.Note = req.Remark
	user := service.BizCtx().GetUser(ctx)
	input.StoreId = user.StoreId
	input.UserId = user.UserId
	input.UserAccount = user.UserNickname
	input.NoteType = consts.NoteTypePickReturn

	var _, errSrv = service.OrderNote().Add(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnRemarkAddRes{}

	return res, nil
}

func (c *cSellerPickReturn) EditRemark(ctx context.Context, req *trade.SellerPickReturnRemarkEditReq) (res *trade.SellerPickReturnRemarkAddRes, err error) {
	input := do.OrderNote{}
	input.Id = req.Id
	input.Note = req.Remark
	user := service.BizCtx().GetUser(ctx)
	input.StoreId = user.StoreId
	input.UserId = user.UserId
	input.UserAccount = user.UserNickname
	input.NoteType = consts.NoteTypePickReturn

	var _, errSrv = service.OrderNote().Edit(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	res = &trade.SellerPickReturnRemarkAddRes{}

	return res, nil
}

func (c *cSellerPickReturn) RemoveRemark(ctx context.Context, req *trade.SellerPickReturnRemarkRemoveReq) (res *trade.SellerPickReturnRemarkAddRes, err error) {
	list, errGet := service.OrderNote().Gets(ctx, req.Ids)
	if errGet != nil {
		return nil, errGet
	}
	for _, v := range list {
		if v.UserId != service.BizCtx().GetUserId(ctx) || v.StoreId != service.BizCtx().GetStoreId(ctx) {
			return nil, gerror.New("无权限删除")
		}
	}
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
