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
	BuyerOrderReturn = cBuyerOrderReturn{}
)

type cBuyerOrderReturn struct{}

// List 退款退货列表
func (c *cBuyerOrderReturn) List(ctx context.Context, req *trade.BuyerOrderReturnListReq) (res *trade.BuyerOrderReturnListRes, err error) {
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

	res = &trade.BuyerOrderReturnListRes{}
	gconv.Struct(page, res)
	return res, nil
}

// Get 读取退款退货
func (c *cBuyerOrderReturn) Get(ctx context.Context, req *trade.BuyerOrderReturnDetailReq) (res *trade.BuyerOrderReturnDetailRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	orderReturnRes, err := service.OrderReturn().GetReturn(ctx, req.ReturnId)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerOrderReturnDetailRes{}
	gconv.Struct(orderReturnRes, res)

	return res, nil
}

// Edit 确认退货出货单号
func (c *cBuyerOrderReturn) Edit(ctx context.Context, req *trade.BuyerOrderReturnEditReq) (res *trade.BuyerOrderReturnEditRes, err error) {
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
		return &trade.BuyerOrderReturnEditRes{ReturnId: orderReturn.ReturnId}, nil
	}

	return nil, gerror.New("编辑失败")
}

// Cancel 取消退款订单
func (c *cBuyerOrderReturn) Cancel(ctx context.Context, req *trade.BuyerOrderReturnCancelReq) (res *trade.BuyerOrderReturnCancelRes, err error) {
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

		return &trade.BuyerOrderReturnCancelRes{}, nil
	}

	return nil, gerror.New("取消失败")
}

// ReturnItem 订单item详情,列出订单的item，及退款详情
func (c *cBuyerOrderReturn) ReturnItem(ctx context.Context, req *trade.BuyerOrderReturnItemReq) (res *trade.BuyerOrderReturnItemRes, err error) {
	userId := service.BizCtx().GetUserId(ctx)
	if g.IsEmpty(userId) {
		return nil, gerror.New(g.I18n().Translate(ctx, "请先登录！"))
	}

	orderReturnItemVo, err := service.OrderReturn().ReturnItem(ctx, req.OrderId, req.OrderItemId, userId)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerOrderReturnItemRes{}
	gconv.Struct(orderReturnItemVo, res)

	return res, nil
}

//售后服务类型有4种类型，退款、退货、换货、维修(10.30实现第一种，其余为预留扩展，维修对于生鲜产品类不存在，但对于餐饮大件工具如冰柜等是有意义的)

//订单有4种状态，未申请售后，售后申请等待商家处理（售后中），售后成功，售后关闭
//订单的未申请售后：状态限制条件，所有商品Item SKU均处于-10未申请售后状态
//订单的售后中：状态限制条件，只要当商品Item SKU有部分处于-20售后中状态，则订单处于-20售后中状态
//订单的售后成功：状态限制条件，没有任何一个商品Item SKU处于-20售后中状态，并且至少有一个处于商品Item处于售后成功状态
//订单的售后关闭：状态限制条件，所有的商品均处于售后关闭-40

//商品Item SKU如果已经处于售后关闭状态，不允许再次更改
//商品Item SKU申请一次售后，取售后服务类型4种的一种（退款、退货、换货、维修），申请后的状态为 售后中-20
//如果商品Item SKU的申请数量为该商品所有数量，则售后成功后，置为售后关闭状态
//如果商品Item SKU的申请数量小于该商品所有数量，则售后成功后，状态仍为售后成功状态
//允许商品Item SKU的多次售后申请，商品申请数量不大于商品所有数量即可

//trade_order_base表，新增return_state_id, int4, 未申请售后-10(默认); 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;
//trade_order_item表，新增return_state_id, int4, 未申请售后-10(默认); 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;
//额外条件(需求)：确认收货48小时，则将订单及相关商品置于售后关闭状态（这条主要是针对生鲜产品保质期短的问题，时间太长就不允许申请售后）。颖链后台可配置时间。

// Add 添加退款退货
func (c *cBuyerOrderReturn) Add(ctx context.Context, req *trade.BuyerOrderReturnAddReq) (res *trade.BuyerOrderReturnAddRes, err error) {
	orderReturnInput := new(model.BuyerOrderReturnInput)
	if err := gconv.Struct(req, orderReturnInput); err != nil {
		return nil, err
	}
	orderReturnInput.StoreId = service.BizCtx().GetStoreId(ctx)

	//判断订单是否具备可退款的基础条件
	_, errReturnable := service.OrderBase().IsOrderReturnable(ctx, orderReturnInput)
	if errReturnable != nil {
		return nil, errReturnable
	}

	var returnId = ""

	returnId, err = service.OrderReturn().AddFullItems(ctx, orderReturnInput)
	if err != nil {
		return nil, err
	}

	res = &trade.BuyerOrderReturnAddRes{}
	res.ReturnId = returnId

	return res, nil
}

// AddPreview 添加退款退货预览
func (c *cBuyerOrderReturn) AddPreview(ctx context.Context, req *trade.BuyerOrderReturnAddPreviewReq) (res *trade.BuyerOrderReturnAddPreviewRes, err error) {
	orderReturnInput := new(model.BuyerOrderReturnInput)
	if err := gconv.Struct(req, orderReturnInput); err != nil {
		return nil, err
	}

	//计算商品退款额度
	itemsCalc, errCalc := service.OrderReturn().CalcItemsReturnAmount(ctx, orderReturnInput)
	if errCalc != nil {
		return nil, errCalc
	}

	res = &trade.BuyerOrderReturnAddPreviewRes{
		ServiceTypeId:      itemsCalc.ServiceTypeId,
		OrderId:            itemsCalc.OrderId,
		ReturnItems:        itemsCalc.ReturnItems,
		ReturnAllFlag:      itemsCalc.ReturnAllFlag,
		ReturnRefundAmount: itemsCalc.ReturnRefundAmount,
	}

	return res, nil
}

// AllDetail 订单的所有售后商品详情
func (c *cBuyerOrderReturn) AllDetail(ctx context.Context, req *trade.BuyerOrderReturnAllDetailReq) (res *trade.BuyerOrderReturnAllDetailRes, err error) {

	res = &trade.BuyerOrderReturnAllDetailRes{}

	result, err := service.OrderReturn().GetAllReturn(ctx, &model.BuyerOrderReturnListInput{
		OrderId:         req.OrderId,
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return nil, err
	}
	res = (*trade.BuyerOrderReturnAllDetailRes)(result)
	return res, nil
}
