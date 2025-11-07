package trade

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/code"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	BuyerOrder = cBuyerOrder{}
)

type cBuyerOrder struct{}

// List 订单列表信息
func (c *cBuyerOrder) List(ctx context.Context, req *trade.BuyerOrderListReq) (res *trade.BuyerOrderListRes, err error) {
	input := model.BuyerOrderListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.BuyerStoreId = service.BizCtx().GetStoreId(ctx)
	var result, errList = service.Order().GetListForBuyer(ctx, &input)

	if errList != nil {
		return nil, errList
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Detail 订单详细信息
func (c *cBuyerOrder) Detail(ctx context.Context, req *trade.BuyerOrderDetailReq) (res *trade.BuyerOrderDetailRes, err error) {
	var result, errSrv = service.Order().GetDetailForBuyer(ctx, req.OrderId)

	if errSrv != nil {
		err = errSrv
	}
	if result == nil {
		return nil, gerror.New("订单不存在")
	}
	//只能访问自己的订单
	if result.BuyerStoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.New("订单不存在")
	}

	if errScan := gconv.Scan(result, &res); errScan != nil {
		return nil, errScan
	}

	return
}

// Add 添加订单
func (c *cBuyerOrder) Add(ctx context.Context, req *trade.BuyerOrderAddReq) (res *trade.BuyerOrderAddRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	input := &model.BuyerOrderAddInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	if !g.IsEmpty(req.OrderMessage) {
		input.Message = req.OrderMessage
	}
	input.Items = make([]*model.OrderCartItem, 0, len(req.CartItems))
	for _, item := range req.CartItems {
		cartItem := &model.OrderCartItem{
			ProductId:    item.ProductId,
			ItemId:       item.ItemId,
			UnitId:       item.UnitId,
			CartQuantity: item.CartQuantity,
		}
		input.Items = append(input.Items, cartItem)
	}
	input.Extra = &model.OrderAddExtra{
		BuyerId:           service.BizCtx().GetUserId(ctx),
		BuyerStoreId:      service.BizCtx().GetStoreId(ctx),
		OrderType:         consts.OrderTypeBuyerCreate,
		IsUpdateAddress:   true,
		IsNeedCustomerPay: true,
	}

	res = &trade.BuyerOrderAddRes{}

	success, errAdd := service.Order().Add(ctx, input)
	if errAdd != nil {
		return nil, errAdd
	}
	errStruct := gconv.Struct(success, res)
	if errStruct != nil {
		return nil, errStruct
	}
	return
}

// Preview 预览订单
func (c *cBuyerOrder) Preview(ctx context.Context, req *trade.BuyerOrderPreviewReq) (res *trade.BuyerOrderPreviewRes, err error) {
	input := &model.BuyerOrderAddInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	if !g.IsEmpty(req.OrderMessage) {
		input.Message = req.OrderMessage
	}
	input.Items = make([]*model.OrderCartItem, 0, len(req.CartItems))
	for _, item := range req.CartItems {
		cartItem := &model.OrderCartItem{
			ProductId:    item.ProductId,
			ItemId:       item.ItemId,
			UnitId:       item.UnitId,
			CartQuantity: item.CartQuantity,
		}
		input.Items = append(input.Items, cartItem)
	}
	input.Extra = &model.OrderAddExtra{
		BuyerId:           service.BizCtx().GetUserId(ctx),
		BuyerStoreId:      service.BizCtx().GetStoreId(ctx),
		OrderType:         consts.OrderTypeBuyerCreate,
		IsUpdateAddress:   true,
		IsNeedCustomerPay: true,
	}
	res = &trade.BuyerOrderPreviewRes{}

	success, errPreview := service.Order().Preview(ctx, input)
	if errPreview != nil {
		return nil, errPreview
	}
	errStruct := gconv.Struct(success, res)
	if errStruct != nil {
		return nil, errStruct
	}

	return
}

// Cancel 取消订单
func (c *cBuyerOrder) Cancel(ctx context.Context, req *trade.BuyerOrderCancelReq) (res *trade.BuyerOrderCancelRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	orderBase, errOrderBase := service.OrderBase().Gets(ctx, req.OrderId)
	if errOrderBase != nil {
		return nil, errOrderBase
	}

	if orderBase == nil {
		return nil, gerror.New("订单不存在")
	}
	for i := range orderBase {
		if orderBase[i].BuyerStoreId != service.BizCtx().GetStoreId(ctx) {
			return nil, gerror.NewCode(code.AuthNoDataWPerm)
		}
	}

	res = &trade.BuyerOrderCancelRes{
		Err: make(map[string]string),
	}

	for _, orderId := range req.OrderId {
		var _, errCancel = service.Order().Cancel(ctx, orderId, req.OrderCancelReason)

		if errCancel != nil {
			g.Log().Error(ctx, "errorCancel", errCancel)
			res.Err[orderId] = errCancel.Error()
		} else {
			res.OrderId = append(res.OrderId, orderId)
		}
	}

	if len(res.OrderId) == 0 {
		err = gerror.New("未更改到符合条件的订单！")
	}

	return res, nil
}

// Receive 确认收货
func (c *cBuyerOrder) Receive(ctx context.Context, req *trade.BuyerOrderReceiveReq) (res *trade.BuyerOrderReceiveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	res = &trade.BuyerOrderReceiveRes{
		Err: make(map[string]string),
	}

	mp := make(map[string]*entity.OrderBase)
	for _, order := range req.OrderIds {
		orderId := order.OrderId
		orderBase, _ := service.OrderBase().Get(ctx, orderId)
		if orderBase == nil {
			return nil, gerror.New("订单不存在")
		}

		if orderBase.BuyerStoreId != service.BizCtx().GetStoreId(ctx) {
			return nil, gerror.NewCode(code.AuthNoDataWPerm)
		}
		mp[order.OrderId] = orderBase

		//itemQueryWrapper := &do.OrderReturnItemListInput{Where: do.OrderReturnItem{OrderId: orderId}}
		//orderReturnItems, _ := service.OrderReturnItem().Find(ctx, itemQueryWrapper)
		//if len(orderReturnItems) > 0 {
		//	for _, item := range orderReturnItems {
		//		if item.ReturnStateId != consts.RETURN_PROCESS_FINISH && item.ReturnStateId != consts.RETURN_PROCESS_CANCEL {
		//			return nil, gerror.New("有订单在售后处理中，不能确认收货")
		//		}
		//	}
		//}
	}
	for _, order := range req.OrderIds {
		receiveReq := make([]*model.ReceiveItem, 0, len(order.Items))
		for i := range order.Items {
			receiveReq = append(receiveReq, &model.ReceiveItem{
				ProductId: order.Items[i].ProductId,
				ItemId:    order.Items[i].ItemId,
			})
		}

		_, errorReceive := service.Order().Receive(ctx, &model.OrderReceiveInput{
			OrderId:        order.OrderId,
			Items:          receiveReq,
			ReceiveFlag:    false,
			OrderStateNote: req.OrderFinanceReason,
		})

		if errorReceive != nil {
			g.Log().Error(ctx, "errorReceive", errorReceive)
			res.Err[order.OrderId] = errorReceive.Error()
		} else {
			res.OrderId = append(res.OrderId, order.OrderId)
		}
	}

	if len(res.OrderId) == 0 {
		return nil, gerror.New("未更改到符合条件的订单！")
	}

	return res, nil
}

// Comment 评价
func (c *cBuyerOrder) Comment(ctx context.Context, req *trade.BuyerOrderCommentReq) (res *trade.BuyerOrderCommentRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	user := service.BizCtx().GetUser(ctx)
	res = &trade.BuyerOrderCommentRes{}

	mp := make(map[uint64]*entity.OrderItem)
	for _, order := range req.OrderIds {
		for _, item := range order.Items {

			orderItem, _ := service.OrderItem().Find(ctx, &do.OrderItemListInput{
				BaseList: ml.BaseList{},
				Where: do.OrderItem{
					OrderId: order.OrderId,
					ItemId:  item.ItemId,
				},
			})
			if orderItem == nil || len(orderItem) == 0 {
				return nil, gerror.New("订单不存在")
			}

			if orderItem[0].BuyerStoreId != service.BizCtx().GetStoreId(ctx) {
				return nil, gerror.NewCode(code.AuthNoDataWPerm)
			}
			mp[item.ItemId] = orderItem[0]
		}
	}
	comments := make([]*do.ProductComment, 0, 10)
	for _, order := range req.OrderIds {
		for _, item := range order.Items {
			if len(item.CommentTag) <= 0 {
				continue
			}
			ct := &do.ProductComment{
				OrderId:        order.OrderId,
				ProductId:      mp[item.ItemId].ProductId,
				ItemId:         item.ItemId,
				ItemName:       mp[item.ItemId].ItemName,
				UserId:         user.UserId,
				UserName:       user.UserNickname,
				StoreId:        mp[item.ItemId].StoreId,
				BuyerStoreId:   user.StoreId,
				CommentTags:    item.CommentTag,
				CommentContent: item.CommentContent,
			}
			if !g.IsEmpty(item.CommentId) {
				ct.CommentId = item.CommentId
			}
			comments = append(comments, ct)
		}
	}
	if len(comments) == 0 {
		return nil, gerror.New("评价内容不能为空")
	}
	if errSrv := service.ProductComment().BatchSave(ctx, comments); errSrv != nil {
		return nil, errSrv
	}

	return res, nil
}

// LogisticsTrack 物流信息
func (c *cBuyerOrder) LogisticsTrack(ctx context.Context, req *trade.BuyerLogisticsTrackReq) (res *trade.BuyerLogisticsTrackRes, err error) {
	orderLogistics, _ := service.OrderLogistics().Get(ctx, req.LogisticId)
	if orderLogistics == nil {
		return nil, gerror.New("订单不存在")
	}

	result, errSrv := service.LogisticsTrack().Get(ctx, req.LogisticId)
	if errSrv != nil {
		return nil, errSrv
	}

	if errStruct := gconv.Struct(result, &res); errStruct != nil {
		return nil, errStruct
	}

	return
}

/*
// StoreEvaluationWithContent 读取订单商品
func (c *cBuyerOrder) StoreEvaluationWithContent(ctx context.Context, orderId string) (*model.CommonRes, error) {
	return service.ProductComment.StoreEvaluationWithContent(orderId)
}

// AddOrderComment 添加订单评论
func (c *cBuyerOrder) AddOrderComment(ctx context.Context, req *trade.UserOrderCommentReq) (*trade.UserOrderCommentRes, error) {
	userId := service.ContextUtil.CheckLoginUserId(ctx)
	orderBase, err := service.OrderBase.Get(ctx, req.OrderId)
	if err != nil {
		return nil, err
	}

	if !gutil.CheckDataRights(userId, orderBase, "UserId") {
		return nil, model.BusinessException(ResultCode.FORBIDDEN)
	}

	err = service.ProductComment.AddOrderComment(req.OrderId)
	if err != nil {
		return nil, err
	}

	return model.Success(), nil
}
*/

// OrderNum 获取用户中心订单数量
func (c *cBuyerOrder) OrderNum(ctx context.Context, req *trade.BuyerOrderNumReq) (*trade.BuyerOrderNumRes, error) {
	userId := service.BizCtx().GetUserId(ctx)
	info, err := service.Order().GetOrderStatisticsInfo(ctx, userId)

	res := &trade.BuyerOrderNumRes{}
	gconv.Struct(info, res)

	return res, err
}

// BuyerAccountsPayable 获取采购商应付账款
func (c *cBuyerOrder) BuyerAccountsPayable(ctx context.Context, req *trade.BuyerAccountsPayableReq) (*trade.BuyerAccountsPayableRes, error) {
	res := &trade.BuyerAccountsPayableRes{}

	list, err := service.Order().BuyerAccountsPayableList(ctx, &model.BuyerAccountsPayableListInput{
		StoreId:         service.BizCtx().GetStoreId(ctx),
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return nil, err
	}
	res = (*trade.BuyerAccountsPayableRes)(list)
	return res, err
}
