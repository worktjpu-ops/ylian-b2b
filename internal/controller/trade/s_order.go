package trade

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"yinglianai.com/internal/consts"
	"yinglianai.com/utility/code"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/trade"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerOrder = cSellerOrder{}
)

type cSellerOrder struct{}

// Add 添加订单
func (c *cSellerOrder) Add(ctx context.Context, req *trade.SellerOrderAddReq) (res *trade.SellerOrderAddRes, err error) {
	input := &model.BuyerOrderAddInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	if !g.IsEmpty(req.Remark) {
		input.Remark = req.Remark
	}
	input.Items = make([]*model.OrderCartItem, 0, len(req.CartItems))
	for _, item := range req.CartItems {
		cartItem := &model.OrderCartItem{
			ProductId:          item.ProductId,
			ItemId:             item.ItemId,
			UnitId:             item.UnitId,
			CartQuantity:       item.CartQuantity,
			SellerSpecifyPrice: item.SellerSpecifyPrice,
		}
		input.Items = append(input.Items, cartItem)
	}
	input.Extra = &model.OrderAddExtra{
		BuyerStoreId:      req.BuyerStoreId,
		SellerId:          service.BizCtx().GetUserId(ctx),
		StoreId:           service.BizCtx().GetStoreId(ctx),
		EmployeeId:        req.EmployeeId,
		OrderType:         consts.OrderTypeSellerCreate,
		IsUpdateAddress:   true,
		IsNeedCustomerPay: req.IsNeedCustomerPay,
	}

	res = &trade.SellerOrderAddRes{}

	result, errAdd := service.Order().Add(ctx, input)
	if errAdd != nil {
		return nil, errAdd
	}
	res = (*trade.SellerOrderAddRes)(result)
	return res, nil
}

// Edit 编辑订单
func (c *cSellerOrder) Edit(ctx context.Context, req *trade.SellerOrderEditReq) (res *trade.SellerOrderAddRes, err error) {
	input := &model.BuyerOrderAddInput{}
	errScan := gconv.Scan(req, &input)
	if errScan != nil {
		return nil, errScan
	}

	if !g.IsEmpty(req.Remark) {
		input.Remark = req.Remark
	}
	input.Items = make([]*model.OrderCartItem, 0, len(req.CartItems))
	for _, item := range req.CartItems {
		cartItem := &model.OrderCartItem{
			ProductId:          item.ProductId,
			ItemId:             item.ItemId,
			UnitId:             item.UnitId,
			CartQuantity:       item.CartQuantity,
			SellerSpecifyPrice: item.SellerSpecifyPrice,
		}
		input.Items = append(input.Items, cartItem)
	}
	input.Extra = &model.OrderAddExtra{
		BuyerStoreId:      req.BuyerStoreId,
		SellerId:          service.BizCtx().GetUserId(ctx),
		StoreId:           service.BizCtx().GetStoreId(ctx),
		EmployeeId:        req.EmployeeId,
		OrderType:         consts.OrderTypeSellerCreate,
		OrderId:           req.OrderId,
		IsUpdateAddress:   false,
		IsNeedCustomerPay: req.IsNeedCustomerPay,
	}
	if req.UdId > 0 {
		input.Extra.IsUpdateAddress = true
	}

	res = &trade.SellerOrderAddRes{}

	result, errAdd := service.Order().Edit(ctx, input)
	if errAdd != nil {
		return nil, errAdd
	}
	res = (*trade.SellerOrderAddRes)(result)
	return res, nil
}

// Detail 订单详情
func (c *cSellerOrder) Detail(ctx context.Context, req *trade.SellerOrderDetailReq) (res *trade.SellerOrderDetailRes, err error) {
	input := &model.SellerOrderDetailInput{}
	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.SellerOrder().GetDetail(ctx, input)

	if errSrv != nil {
		err = errSrv
	}
	if result == nil {
		return nil, gerror.New("订单不存在")
	}
	//只能访问自己的订单
	if result.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.New("订单不存在")
	}
	res = (*trade.SellerOrderDetailRes)(result)

	return
}

func (c *cSellerOrder) DetailSku(ctx context.Context, req *trade.SellerOrderDetailSkuReq) (res *trade.SellerOrderDetailSkuRes, err error) {
	input := &model.SellerOrderDetailSkuInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errSrv = service.SellerOrder().GetDetailSku(ctx, input)

	if errSrv != nil {
		err = errSrv
	}
	if result == nil {
		return nil, gerror.New("订单不存在")
	}

	res = (*trade.SellerOrderDetailSkuRes)(&result)

	return
}

// List	订单列表
func (c *cSellerOrder) List(ctx context.Context, req *trade.SellerOrderListReq) (res *trade.SellerOrderListRes, err error) {
	input := model.SellerOrderListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var result, errList = service.SellerOrder().GetList(ctx, &input)
	if errList != nil {
		return nil, errList
	}
	if result == nil {
		return nil, nil
	}
	res = (*trade.SellerOrderListRes)(result)

	return
}

// Cancel 取消订单
func (c *cSellerOrder) check(ctx context.Context, orderIds []string) error {
	orderBase, errOrderBase := service.OrderBase().Gets(ctx, orderIds)
	if errOrderBase != nil {
		return errOrderBase
	}

	if orderBase == nil {
		return gerror.New("订单不存在")
	}
	for i := range orderBase {
		if orderBase[i].StoreId != service.BizCtx().GetStoreId(ctx) {
			return gerror.NewCode(code.AuthNoDataWPerm)
		}
	}
	return nil
}

// Cancel 取消订单
func (c *cSellerOrder) Cancel(ctx context.Context, req *trade.SellerOrderCancelReq) (res *trade.SellerOrderCancelRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, req.OrderId); err != nil {
		return nil, err
	}

	res = &trade.SellerOrderCancelRes{
		Err: make(map[string]string),
	}
	for _, orderId := range req.OrderId {
		var _, errorCancel = service.Order().Cancel(ctx, orderId, req.OrderCancelReason)

		if errorCancel != nil {
			g.Log().Error(ctx, errorCancel)
			res.Err[orderId] = errorCancel.Error()
		} else {
			res.OrderId = append(res.OrderId, orderId)
		}
	}

	if len(res.OrderId) == 0 {
		err = gerror.New("未更改到符合条件的订单！")
	}

	return res, nil
}

// Review 审核订单
func (c *cSellerOrder) Review(ctx context.Context, req *trade.SellerOrderReviewReq) (res *trade.SellerOrderReviewRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, req.OrderId); err != nil {
		return nil, err
	}

	res = &trade.SellerOrderReviewRes{
		Err: make(map[string]string),
	}
	for _, orderId := range req.OrderId {
		var _, errReview = service.Order().Review(ctx, orderId, req.OrderReviewReason)

		if errReview != nil {
			g.Log().Error(ctx, errReview)
			res.Err[orderId] = errReview.Error()
		} else {
			res.OrderId = append(res.OrderId, orderId)
		}
	}

	if len(res.OrderId) == 0 {
		err = gerror.New("未更改到符合条件的订单！")
	}

	return res, nil
}

// Finance 财务审核
func (c *cSellerOrder) Finance(ctx context.Context, req *trade.SellerOrderFinanceReq) (res *trade.SellerOrderFinanceRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, req.OrderId); err != nil {
		return nil, err
	}

	res = &trade.SellerOrderFinanceRes{
		Err: make(map[string]string),
	}
	for _, orderId := range req.OrderId {
		var _, errFinance = service.Order().Finance(ctx, orderId, req.OrderFinanceReason)

		if errFinance != nil {
			g.Log().Error(ctx, errFinance)
			res.Err[orderId] = errFinance.Error()
		} else {
			res.OrderId = append(res.OrderId, orderId)
		}
	}

	if len(res.OrderId) == 0 {
		err = gerror.New("未更改到符合条件的订单！")
	}

	return res, nil
}

// Picking 出库审核
func (c *cSellerOrder) Picking(ctx context.Context, req *trade.SellerOrderPickingReq) (res *trade.SellerOrderPickingRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, []string{req.OrderId}); err != nil {
		return nil, err
	}
	input := &model.OrderPickingInput{}
	if errScan := gconv.Scan(req, input); errScan != nil {
		return nil, errScan
	}
	input.BillTypeId = consts.BillTypeSo
	input.TransportTypeId = consts.StockOutSale
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.WarehouseFlag = true

	var errPicking = service.Order().Picking(ctx, input)

	if errPicking != nil {
		return nil, errPicking
	}

	return res, nil
}

// Shipping 发货审核
func (c *cSellerOrder) Shipping(ctx context.Context, req *trade.SellerOrderShippingReq) (res *trade.SellerOrderShippingRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, []string{req.OrderId}); err != nil {
		return nil, err
	}

	input := &model.OrderShippingInput{}
	if errScan := gconv.Scan(req, input); errScan != nil {
		return nil, errScan
	}
	input.SellerId = service.BizCtx().GetUserId(ctx)
	input.StoreId = service.BizCtx().GetStoreId(ctx)
	input.LogisticState = consts.LogisticsStateShipped

	var errShipping = service.Order().Shipping(ctx, input)

	if errShipping != nil {
		return nil, errShipping
	}

	return res, nil
}

// Receive 收货审核
func (c *cSellerOrder) Receive(ctx context.Context, req *trade.SellerOrderReceiveReq) (res *trade.SellerOrderReceiveRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}

	if err := c.check(ctx, req.OrderId); err != nil {
		return nil, err
	}

	res = &trade.SellerOrderReceiveRes{
		Err: make(map[string]string),
	}
	for _, orderId := range req.OrderId {
		_, errorReceive := service.Order().Receive(ctx, &model.OrderReceiveInput{
			OrderId:        orderId,
			Items:          nil,
			ReceiveFlag:    true,
			OrderStateNote: "",
		})

		if errorReceive != nil {
			g.Log().Error(ctx, errorReceive)
			res.Err[orderId] = errorReceive.Error()
		} else {
			res.OrderId = append(res.OrderId, orderId)
		}
	}

	if len(res.OrderId) == 0 {
		return nil, gerror.New("未更改到符合条件的订单！")
	}

	return res, nil
}

// StateReBack 状态退回
func (c *cSellerOrder) StateReBack(ctx context.Context, req *trade.SellerOrderStateReBackReq) (res *trade.SellerOrderStateReBackRes, err error) {
	// 店铺是否审核通过
	if errState := service.StoreInfo().IsCertPassed(ctx, service.BizCtx().GetStoreId(ctx)); errState != nil {
		return nil, errState
	}
	if err := c.check(ctx, []string{req.OrderId}); err != nil {
		return nil, err
	}
	input := &model.OrderStatReBackInput{}
	if errScan := gconv.Scan(req, input); errScan != nil {
		return nil, errScan
	}

	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errShipping = service.Order().StateReBack(ctx, input)

	if errShipping != nil {
		return nil, errShipping
	}

	return res, nil
}

// ListStateLog 操作日志
func (c *cSellerOrder) ListStateLog(ctx context.Context, req *trade.SellerOrderStateLogListReq) (res *trade.SellerOrderStateLogListRes, err error) {
	input := do.OrderStateLogListInput{}
	gconv.Scan(req, &input)

	ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)

	var result, error = service.OrderStateLog().List(ctx, &input)

	if error != nil {
		err = error
	}

	gconv.Scan(result, &res)

	return
}
func (c *cSellerOrder) EditOrderStateLog(ctx context.Context, req *trade.SellerEditOrderStateLogReq) (res *trade.SellerEditOrderStateLogRes, err error) {
	input := do.OrderStateLog{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	var _, errSrv = service.OrderStateLog().Edit(ctx, &input)

	if errSrv != nil {
		err = errSrv
	}

	return
}

// LogisticsTrack 物流信息
func (c *cSellerOrder) LogisticsTrack(ctx context.Context, req *trade.SellerLogisticsTrackReq) (res *trade.SellerLogisticsTrackRes, err error) {
	orderLogistics, _ := service.OrderLogistics().Get(ctx, req.LogisticId)
	if orderLogistics == nil {
		return nil, gerror.New("订单不存在")
	}

	if orderLogistics.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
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

// MapSub 地图轨迹订阅
func (c *cSellerOrder) MapSub(ctx context.Context, req *trade.SellerLogisticsMapSubTrackReq) (res *trade.SellerLogisticsMapSubTrackRes, err error) {
	orderLogistics, _ := service.OrderLogistics().Get(ctx, req.LogisticId)
	if orderLogistics == nil {
		return nil, gerror.New("订单不存在")
	}

	if orderLogistics.StoreId != service.BizCtx().GetStoreId(ctx) {
		return nil, gerror.NewCode(code.AuthNoDataWPerm)
	}

	errSrv := service.LogisticsTrack().SubscribeMap(ctx, req.LogisticId)
	if errSrv != nil {
		return nil, errSrv
	}

	return &trade.SellerLogisticsMapSubTrackRes{}, nil
}

// PollTrack 物流信息
func (c *cSellerOrder) PollTrack(ctx context.Context, req *trade.SellerLogisticsPollTrackReq) (res *trade.SellerLogisticsPollTrackRes, err error) {

	errPollMap := service.LogisticsTrack().PollMap(ctx, &req.Kd100MapPollReq)

	r := ghttp.RequestFromCtx(ctx)
	r.Response.WriteJsonExit(errPollMap)

	return nil, nil
}

func (c *cSellerOrder) OrderListExport(ctx context.Context, req *trade.SellerOrderListExportReq) (res *trade.SellerOrderListExportRes, err error) {
	input := model.SellerOrderListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errList = service.SellerOrder().ExportList(ctx, &input)
	if errList != nil {
		return nil, errList
	}

	return &trade.SellerOrderListExportRes{}, nil
}

func (c *cSellerOrder) OrderDetailExport(ctx context.Context, req *trade.SellerOrderDetailExportReq) (res *trade.SellerOrderListExportRes, err error) {
	input := model.SellerOrderListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errList = service.SellerOrder().ExportSkuList(ctx, &input)
	if errList != nil {
		return nil, errList
	}

	return &trade.SellerOrderListExportRes{}, nil
}
func (c *cSellerOrder) OrderPickExport(ctx context.Context, req *trade.SellerOrderPickExportReq) (res *trade.SellerOrderListExportRes, err error) {
	input := model.SellerOrderListInput{}

	if errScan := gconv.Scan(req, &input); errScan != nil {
		return nil, errScan
	}
	input.StoreId = service.BizCtx().GetStoreId(ctx)

	var errList = service.SellerOrder().ExportSkuPickList(ctx, &input)
	if errList != nil {
		return nil, errList
	}

	return &trade.SellerOrderListExportRes{}, nil
}
