package trade

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerReturn = cBuyerReturn{}
)

type cBuyerReturn struct{}

// List 退款退货列表
func (c *cBuyerReturn) List(ctx context.Context, req *trade.BuyerReturnListReq) (res *trade.BuyerReturnListRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	req.BuyerUserId = userId

	input := &do.OrderReturnListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	page, err := service.OrderReturn().GetList(ctx, input)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerReturnListRes{}
	gconv.Struct(page, res)
	return res, nil
}

// Get 读取退款退货
func (c *cBuyerReturn) Get(ctx context.Context, req *trade.BuyerReturnDetailReq) (res *trade.BuyerReturnDetailRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	orderReturnRes, err := service.OrderReturn().GetReturn(ctx, req.ReturnId)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerReturnDetailRes{}
	gconv.Struct(orderReturnRes, res)

	return res, nil
}

// Edit 确认退货出货单号
func (c *cBuyerReturn) Edit(ctx context.Context, req *trade.BuyerReturnEditReq) (res *trade.BuyerReturnEditRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	orderReturn := new(do.OrderReturn)
	gconv.Struct(req, orderReturn)

	returnOrder, err := service.OrderReturn().Get(ctx, req.ReturnId)
	if err != nil {
		return nil, err
	}

	if returnOrder.BuyerUserId == userId {
		success, err := service.OrderReturn().EditReturn(ctx, orderReturn)
		if err != nil || !success {
			return nil, err
		}
		return &trade.BuyerReturnEditRes{ReturnId: orderReturn.ReturnId}, nil
	}

	return nil, gerror.New("编辑失败")
}

// Cancel 取消退款订单
func (c *cBuyerReturn) Cancel(ctx context.Context, req *trade.BuyerReturnCancelReq) (res *trade.BuyerReturnCancelRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	returnOrder, err := service.OrderReturn().Get(ctx, req.ReturnId)
	if err != nil {
		return nil, err
	}
	if returnOrder.BuyerUserId == userId {
		success, err := service.OrderReturn().Cancel(ctx, req.ReturnId, userId)
		if err != nil || !success {
			return nil, err
		}

		return &trade.BuyerReturnCancelRes{}, nil
	}

	return nil, gerror.New("取消失败")
}

// ReturnItem 订单item详情,列出订单的item，及退款详情
func (c *cBuyerReturn) ReturnItem(ctx context.Context, req *trade.BuyerReturnItemReq) (res *trade.BuyerReturnItemRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	orderReturnItemVo, err := service.OrderReturn().ReturnItem(ctx, req.OrderId, req.OrderItemId, userId)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerReturnItemRes{}
	gconv.Struct(orderReturnItemVo, res)

	return res, nil
}

// Add 添加退款退货
func (c *cBuyerReturn) Add(ctx context.Context, req *trade.BuyerReturnAddReq) (res *trade.BuyerReturnAddRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	orderReturnInput := new(model.OrderReturnInput)
	gconv.Struct(req, orderReturnInput)

	orderReturnInput.UserId = userId
	orderReturnInput.ReturnAllFlag = false

	returnItemInputVo := new(model.OrderReturnItemInputVo)
	returnItemInputVo.OrderItemId = req.OrderItemId
	returnItemInputVo.ReturnRefundAmount = req.ReturnRefundAmount
	returnItemInputVo.ReturnItemNum = req.ReturnItemNum
	orderReturnInput.ReturnItems = append(orderReturnInput.ReturnItems, returnItemInputVo)

	returnId, err := service.OrderReturn().AddItem(ctx, orderReturnInput)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerReturnAddRes{}
	res.ReturnId = returnId

	return res, nil
}
