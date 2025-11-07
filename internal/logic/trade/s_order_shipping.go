package trade

import (
	"context"
	"errors"
	"github.com/shopspring/decimal"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type (
	ShippingLogic struct {
	}
	OrderShippingLogic struct {
		ShippingLogic
	}
	LogisticShippingLogic struct {
		ShippingLogic
	}
)

func NewShippingLogic() *ShippingLogic {
	return &ShippingLogic{}
}
func NewLogisticShippingLogic() *LogisticShippingLogic {
	return &LogisticShippingLogic{}
}

func NewOrderShippingLogic() *OrderShippingLogic {
	return &OrderShippingLogic{}
}

func (t *ShippingLogic) checkLogisticAddress(ctx context.Context, d model.DeliveryTypeEnum, in *model.LogisticsAddress) error {
	if d == consts.DeliveryTypeNo {
		return nil
	}
	if in == nil || in.Address == "" || in.Name == "" {
		return gerror.New("发货地址不能为空")
	}
	return nil
}
func (t *ShippingLogic) checkLogisticsInfo(ctx context.Context, d model.DeliveryTypeEnum, in *model.LogisticsInfo) error {
	if d == consts.DeliveryTypeNo {
		return nil
	}
	if in == nil {
		return gerror.New("物流信息不能为空")
	}
	if d == consts.DeliveryTypeExpress {
		if in.ExpressId == 0 {
			return gerror.New("物流公司不能为空")
		}
		if g.IsEmpty(in.ExpressNum) {
			return gerror.New("物流单号不能为空")
		}
		if in.ExpressId > 0 {
			expressBase, errExpressBase := service.ExpressBase().Get(ctx, in.ExpressId)
			if errExpressBase != nil {
				return errExpressBase
			}
			if expressBase == nil {
				return gerror.New("快递公司不存在")
			}
			in.ExpressName = expressBase.ExpressName
		}
	}
	return nil
}

// checkOrderShippingAll 检查订单是否全部发货
func (t *ShippingLogic) checkOrderShippingAll(ctx context.Context, orderId string) (bool, error) {
	q := &do.OrderLogisticsItemListInput{
		Where: do.OrderLogisticsItem{
			OrderId: orderId,
		},
	}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.OrderLogisticsItem.Columns().LogisticState,
		Val:    consts.LogisticsStateCancel,
		Symbol: ml.NE,
	})
	res, err := dao.OrderLogisticsItem.Find(ctx, q)
	if err != nil {
		return false, err
	}
	logisticMp := make(map[int64][]*entity.OrderLogisticsItem, 0)
	for _, v := range res {
		if _, ok := logisticMp[v.OrderItemId]; !ok {
			logisticMp[v.OrderItemId] = make([]*entity.OrderLogisticsItem, 0)
		}
		logisticMp[v.OrderItemId] = append(logisticMp[v.OrderItemId], v)
	}

	skus, errSku := service.OrderItem().Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: orderId}})
	if errSku != nil {
		return false, errSku
	}
	for _, v := range skus {
		if l, ok := logisticMp[int64(v.OrderItemId)]; !ok {
			return false, nil
		} else {
			q1 := decimal.Zero
			//isAll := false
			for _, v1 := range l {
				if model.LogisticStateEnum(v1.LogisticState) == consts.LogisticsStatePending {
					return false, nil
				}
				//if model.ShippingTypeEnum(v1.ShippingType) == consts.ShippingTypeAll {
				//	isAll = true
				//	break
				//}
				q1 = q1.Add(decimal.NewFromFloat(v1.Quantity))
			}
			if !q1.Equal(decimal.NewFromFloat(v.OrderItemQuantity)) {
				return false, nil
			}
		}
	}

	return true, nil
}

// checkSkuShippingQuantity 检查sku发货数量
func (t *ShippingLogic) checkSkuShippingQuantity(ctx context.Context, in *model.OrderLogisticAddInput) error {
	q := &do.OrderLogisticsItemListInput{
		Where: do.OrderLogisticsItem{
			OrderId: in.OrderId,
		},
	}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.OrderLogisticsItem.Columns().LogisticState,
		Val:    consts.LogisticsStateCancel,
		Symbol: ml.NE,
	})
	logisticsItems, err := dao.OrderLogisticsItem.Find(ctx, q)
	if err != nil {
		return err
	}
	logisticMp := make(map[int64][]*entity.OrderLogisticsItem, 0)
	for _, v := range logisticsItems {
		if _, ok := logisticMp[v.OrderItemId]; !ok {
			logisticMp[v.OrderItemId] = make([]*entity.OrderLogisticsItem, 0)
		}
		logisticMp[v.OrderItemId] = append(logisticMp[v.OrderItemId], v)
	}
	skus, errSku := service.OrderItem().Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: in.OrderId}})
	if errSku != nil {
		return errSku
	}

	for i, v := range in.Item {
		if v.ShippingType != consts.ShippingTypeAll {
			return gerror.New("发货类型错误")
		}
		for _, sku := range skus {
			if sku.OrderItemId != uint64(v.OrderItemId) {
				continue
			}
			if logistics, ok := logisticMp[v.OrderItemId]; !ok {
				// 设置全部发货的数据
				if v.ShippingType == consts.ShippingTypeAll {
					in.Item[i].Quantity = sku.OrderItemQuantity
				}
			} else {
				// 判断是否重复发货
				quantity := decimal.Zero
				for _, l := range logistics {
					quantity = quantity.Add(decimal.NewFromFloat(l.Quantity))
				}
				if quantity.GreaterThanOrEqual(decimal.NewFromFloat(sku.OrderItemQuantity)) {
					return errors.New("订单商品已全部发货，不能再发货")
				}
			}
			break
		}
	}
	return nil
}

// checkIsEnableWTS 检查是否启用WTS
func (t *ShippingLogic) checkIsEnableWTS(ctx context.Context) (bool, error) {
	return false, nil
}

// addLogisticAddress 添加物流地址
func (t *ShippingLogic) addLogisticAddress(ctx context.Context, logisticId, orderId string, in *model.LogisticsAddress) error {
	if in == nil {
		return nil
	}
	vo := &do.OrderLogisticsAddress{
		AddressType: consts.LogisticsAddressTypeShipping,
		LogisticId:  logisticId,
		OrderId:     orderId,
	}
	if err := gconv.Scan(in, &vo); err != nil {
		return err
	}
	if _, err := dao.OrderLogisticsAddress.Save(ctx, vo); err != nil {
		return err
	}
	return nil
}

// addLogisticItem 添加物流详情
func (t *ShippingLogic) addLogisticItem(ctx context.Context, logisticId string, in *model.OrderLogisticAddInput) error {
	data := make([]*do.OrderLogisticsItem, 0)
	for _, v := range in.Item {
		vo := &do.OrderLogisticsItem{
			LogisticId:    logisticId,
			StoreId:       in.StoreId,
			OrderId:       in.OrderId,
			OrderItemId:   v.OrderItemId,
			LogisticState: in.LogisticState,
			Remark:        v.Remark,
			ShippingType:  v.ShippingType,
			Quantity:      v.Quantity,
		}
		data = append(data, vo)
	}
	if _, err := dao.OrderLogisticsItem.Saves(ctx, data); err != nil {
		return err
	}
	return nil
}

// CreateLogistic 创建出货单
func (t *LogisticShippingLogic) CreateLogistic(ctx context.Context, in *model.OrderLogisticAddInput) error {
	//如果为出库状态
	orderInfo, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}
	if orderInfo == nil {
		return gerror.NewCode(code.OrderNoExists)
	}
	if orderInfo.OrderIsOut == consts.ORDER_SHIPPED_STATE_YES {
		return gerror.New("订单已全部发货")
	}

	if g.IsEmpty(in.StockBillId) {
		// 检查sku发货数量
		if err := t.checkSkuShippingQuantity(ctx, in); err != nil {
			return err
		}
	} else {
		// 检查sku发货数量
		if err := t.checkSkuShippingQuantityFromStock(ctx, in); err != nil {
			return err
		}
	}

	logisticId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeLogistic)

	input := do.OrderLogistics{
		LogisticId:    logisticId,
		StoreId:       in.StoreId,
		OrderId:       in.OrderId,
		LogisticState: in.LogisticState,
		StockBillId:   in.StockBillId,
	}

	_, errSaveLogistics := dao.OrderLogistics.Save(ctx, &input)
	if errSaveLogistics != nil {
		return errSaveLogistics
	}
	if err := t.addLogisticItem(ctx, logisticId, in); err != nil {
		return err
	}
	return nil
}

// Shipping 从出货单发货
func (t *LogisticShippingLogic) Shipping(ctx context.Context, in *model.OrderLogisticShippingInput) (state uint, err error) {
	state = consts.ORDER_SHIPPED_STATE_NO
	l, errOrderLogistics := service.OrderLogistics().Get(ctx, in.LogisticId)
	if errOrderLogistics != nil {
		return state, errOrderLogistics
	}
	if l == nil {
		return state, gerror.New("无出货单信息")
	}
	if model.LogisticStateEnum(l.LogisticState) != consts.LogisticsStatePending {
		return state, gerror.New("出货单不能发货")
	}
	if err := t.checkLogisticAddress(ctx, in.DeliveryTypeId, in.ShippingAddress); err != nil {
		return state, err
	}
	if err := t.checkLogisticsInfo(ctx, in.DeliveryTypeId, in.Info); err != nil {
		return state, err
	}
	if g.IsEmpty(l.StockBillId) {
		if err := t.picking(ctx, in); err != nil {
			return state, err
		}
	}
	input := do.OrderLogistics{
		LogisticId:      in.LogisticId,
		LogisticState:   in.LogisticState,
		DeliveryTypeId:  in.DeliveryTypeId,
		ExpressName:     nil,
		LogisticsSrv:    "kuaidi100",
		LogisticsRemark: in.LogisticsRemark,
	}
	if in.Info != nil {
		input.ExpressNum = in.Info.ExpressNum
		input.ExpressId = in.Info.ExpressId
		input.ExpressName = in.Info.ExpressName
		input.Other = gconv.String(in.Info)
	}
	_, errSaveLogistics := dao.OrderLogistics.Edit(ctx, in.LogisticId, &input)
	if errSaveLogistics != nil {
		return state, errSaveLogistics
	}
	_, errOrderLogisticsItem := dao.OrderLogisticsItem.EditWhere(ctx, &do.OrderLogisticsItemListInput{
		Where: do.OrderLogisticsItem{
			LogisticId: in.LogisticId,
		},
	}, &do.OrderLogisticsItem{
		LogisticState: in.LogisticState,
	})
	if errOrderLogisticsItem != nil {
		return state, errOrderLogisticsItem
	}
	if in.LogisticState == consts.LogisticsStateShipped {
		if err := t.addLogisticAddress(ctx, in.LogisticId, in.OrderId, in.ShippingAddress); err != nil {
			return state, err
		}
		if in.DeliveryTypeId == consts.DeliveryTypeExpress {
			errSubscribeMap := service.LogisticsTrack().SubscribeMap(ctx, in.LogisticId)
			if errSubscribeMap != nil {
				return state, errSubscribeMap
			}
		}
	}
	isAll, errOrderShippingAll := t.checkOrderShippingAll(ctx, in.OrderId)
	if errOrderShippingAll != nil {
		return state, errOrderShippingAll
	}
	if isAll {
		state = consts.ORDER_SHIPPED_STATE_YES
	} else {
		state = consts.ORDER_SHIPPED_STATE_PART
	}

	_, errOrderInfoEdit := dao.OrderInfo.Edit(ctx, in.OrderId, &do.OrderInfo{OrderIsShipped: state})
	if errOrderInfoEdit != nil {
		return state, errOrderInfoEdit
	}
	return state, nil
}

// picking 从出货单发货
func (t *LogisticShippingLogic) picking(ctx context.Context, in *model.OrderLogisticShippingInput) error {
	lItems, errOrderLogisticsItem := dao.OrderLogisticsItem.Find(ctx, &do.OrderLogisticsItemListInput{
		Where: do.OrderLogisticsItem{
			LogisticId: in.LogisticId,
		},
	})
	if errOrderLogisticsItem != nil {
		return errOrderLogisticsItem
	}
	pickParams := &model.OrderPickingInput{
		OrderId: in.OrderId,
		Items:   make([]*model.PickingItem, 0),
		//BillTypeId:      consts.BillTypeOut,
		TransportTypeId: consts.StockOutSale,
		WarehouseId:     0,
		StockBillDate:   gtime.Now(),
		BillRemark:      "",
		WarehouseFlag:   false,
		StoreId:         in.StoreId,
		SellerId:        in.SellerId,
	}
	skus, errSku := service.OrderItem().Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: in.OrderId}})
	if errSku != nil {
		return errSku
	}

	for _, v := range lItems {
		for _, sku := range skus {
			if sku.OrderItemId != uint64(v.OrderItemId) {
				continue
			}

			vo := &model.PickingItem{
				OrderItemId:      uint64(v.OrderItemId),
				BillItemQuantity: v.Quantity,
				BillItemPrice:    sku.ItemSavePrice,
				BillItemRemark:   "",
			}
			pickParams.Items = append(pickParams.Items, vo)
			break
		}
	}
	_, errDoReviewPicking := NewPickingLogic().Do(ctx, pickParams)
	if errDoReviewPicking != nil {
		return errDoReviewPicking
	}
	return nil
}

// Shipping 订单发货
func (t *OrderShippingLogic) Shipping(ctx context.Context, in *model.OrderShippingInput) (uint, error) {
	state := consts.ORDER_SHIPPED_STATE_NO
	if err := t.checkLogisticAddress(ctx, in.DeliveryTypeId, in.ShippingAddress); err != nil {
		return state, err
	}
	if err := t.checkLogisticsInfo(ctx, in.DeliveryTypeId, in.Info); err != nil {
		return state, err
	}

	//如果为出库状态
	orderInfo, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return state, errOrderInfo
	}
	if orderInfo == nil {
		return state, gerror.NewCode(code.OrderNoExists)
	}
	if orderInfo.OrderIsOut == consts.ORDER_SHIPPED_STATE_YES {
		return state, gerror.New("订单已全部发货")
	}

	if g.IsEmpty(in.StockBillId) {
		// sku出库
		if err := t.picking(ctx, &in.OrderLogisticAddInput); err != nil {
			return state, err
		}
		// 检查sku发货数量
		if err := t.checkSkuShippingQuantity(ctx, &in.OrderLogisticAddInput); err != nil {
			return state, err
		}
	} else {
		// 检查sku发货数量
		if err := t.checkSkuShippingQuantityFromStock(ctx, &in.OrderLogisticAddInput); err != nil {
			return state, err
		}
	}

	logisticId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeLogistic)

	input := do.OrderLogistics{
		LogisticId:      logisticId,
		StoreId:         in.StoreId,
		OrderId:         in.OrderId,
		LogisticState:   in.LogisticState,
		DeliveryTypeId:  in.DeliveryTypeId,
		LogisticsSrv:    "kuaidi100",
		LogisticsState:  0,
		LogisticsRemark: in.LogisticsRemark,
		StockBillId:     in.StockBillId,
	}
	if in.Info != nil {
		input.ExpressNum = in.Info.ExpressNum
		input.ExpressId = in.Info.ExpressId
		input.ExpressName = in.Info.ExpressName
		input.Other = gconv.String(in.Info)
	}

	_, errSaveLogistics := dao.OrderLogistics.Save(ctx, &input)
	if errSaveLogistics != nil {
		return state, errSaveLogistics
	}
	if err := t.addLogisticItem(ctx, logisticId, &in.OrderLogisticAddInput); err != nil {
		return state, err
	}
	if in.LogisticState == consts.LogisticsStateShipped {
		if err := t.addLogisticAddress(ctx, logisticId, in.OrderId, in.ShippingAddress); err != nil {
			return state, err
		}
		if in.DeliveryTypeId == consts.DeliveryTypeExpress {
			errSubscribeMap := service.LogisticsTrack().SubscribeMap(ctx, logisticId)
			if errSubscribeMap != nil {
				return state, errSubscribeMap
			}
		}
	}

	isAll, errOrderShippingAll := t.checkOrderShippingAll(ctx, in.OrderId)
	if errOrderShippingAll != nil {
		return state, errOrderShippingAll
	}
	if isAll {
		state = consts.ORDER_SHIPPED_STATE_YES
	} else {
		state = consts.ORDER_SHIPPED_STATE_PART
	}

	_, errOrderInfoEdit := dao.OrderInfo.Edit(ctx, in.OrderId, &do.OrderInfo{OrderIsShipped: state})
	if errOrderInfoEdit != nil {
		return state, errOrderInfoEdit
	}
	return state, nil
}

// picking 从订单开始出库
func (t *OrderShippingLogic) picking(ctx context.Context, in *model.OrderLogisticAddInput) error {
	pickParams := &model.OrderPickingInput{
		OrderId: in.OrderId,
		Items:   make([]*model.PickingItem, 0),
		//BillTypeId:      consts.BillTypeOut,
		TransportTypeId: consts.StockOutSale,
		StockBillDate:   gtime.Now(),
		BillRemark:      "",
		WarehouseId:     0,
		WarehouseFlag:   false,
		StoreId:         in.StoreId,
		SellerId:        in.SellerId,
	}
	skus, errSku := service.OrderItem().Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: in.OrderId}})
	if errSku != nil {
		return errSku
	}

	for _, v := range in.Item {
		for _, sku := range skus {
			if sku.OrderItemId != uint64(v.OrderItemId) {
				continue
			}

			vo := &model.PickingItem{
				OrderItemId:      uint64(v.OrderItemId),
				BillItemQuantity: v.Quantity,
				BillItemPrice:    sku.ItemSavePrice,
				BillItemRemark:   "",
			}
			pickParams.Items = append(pickParams.Items, vo)
			break
		}
	}

	_, errDoReviewPicking := NewPickingLogic().Do(ctx, pickParams)
	if errDoReviewPicking != nil {
		return errDoReviewPicking
	}
	return nil
}

// checkSkuShippingQuantity 检查sku发货数量
func (t *ShippingLogic) checkSkuShippingQuantityFromStock(ctx context.Context, in *model.OrderLogisticAddInput) error {
	// 出库记录
	billItems, errStockBillItem := dao.StockBillItem.Find(ctx, nil, do.StockBillItem{
		StockBillId: in.StockBillId,
		OrderId:     in.OrderId,
		//BillTypeId:      consts.BillTypeOut,
		TransportTypeId: consts.StockOutSale,
		State:           consts.StockStateReview,
	})
	if errStockBillItem != nil {
		return errStockBillItem
	}

	billMp := make(map[uint64]*entity.StockBillItem, 0)
	for _, v := range billItems {
		billMp[v.OrderItemId] = v
	}
	// 发货记录
	q := &do.OrderLogisticsItemListInput{Where: do.OrderLogisticsItem{OrderId: in.OrderId}}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.OrderLogisticsItem.Columns().LogisticState,
		Val:    consts.LogisticsStateCancel,
		Symbol: ml.NE,
	})
	logisticsItems, err := dao.OrderLogisticsItem.Find(ctx, q)
	if err != nil {
		return err
	}
	logisticMp := make(map[int64][]*entity.OrderLogisticsItem, 0)
	for _, v := range logisticsItems {
		if _, ok := logisticMp[v.OrderItemId]; !ok {
			logisticMp[v.OrderItemId] = make([]*entity.OrderLogisticsItem, 0)
		}
		logisticMp[v.OrderItemId] = append(logisticMp[v.OrderItemId], v)
	}

	skus, errSku := service.OrderItem().Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: in.OrderId}})
	if errSku != nil {
		return errSku
	}

	for _, v := range in.Item {
		if v.ShippingType != consts.ShippingTypeAll {
			return gerror.New("发货类型错误")
		}
		for _, sku := range skus {
			if sku.OrderItemId != uint64(v.OrderItemId) {
				continue
			}
			if bill, ok := billMp[uint64(v.OrderItemId)]; !ok {
				return gerror.Newf("订单商品[%s]未出库", sku.ItemName)
			} else {
				if !decimal.NewFromFloat(bill.BillItemQuantity).Equal(decimal.NewFromFloat(v.Quantity)) {
					return gerror.Newf("订单商品[%s]发货数量[%f]与出库数量[%f]不一致", sku.ItemName, v.Quantity, bill.BillItemQuantity)
				}
			}

			if logistics, ok := logisticMp[v.OrderItemId]; ok {
				// 判断是否重复发货
				quantity := decimal.Zero
				for _, l := range logistics {
					quantity = quantity.Add(decimal.NewFromFloat(l.Quantity))
				}
				if quantity.GreaterThanOrEqual(decimal.NewFromFloat(sku.OrderItemQuantity)) {
					return gerror.Newf("订单商品[%s]已全部发货，不能再发货", sku.ItemName)
				}
			}
			break
		}
	}
	return nil
}
