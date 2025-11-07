package trade

import (
	"context"
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type SellerOrderDetailLogic struct{}

func NewSellerOrderDetailLogic() *SellerOrderDetailLogic {
	return &SellerOrderDetailLogic{}
}

// GetDetail 读取订单
func (s *SellerOrderDetailLogic) GetDetail(ctx context.Context, in *model.SellerOrderDetailInput) (detail *model.SellerOrderDetailVo, err error) {
	detail = &model.SellerOrderDetailVo{
		SellerOrderVo: model.SellerOrderVo{},
		Items:         make([]*model.SellerOrderDetailItemVo, 0),
		LogItems:      make([]*entity.OrderStateLog, 0),
		OrderRemark:   make([]*entity.OrderNote, 0),
	}

	info, errOrderInfo := service.OrderInfo().Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return nil, errOrderInfo
	}
	if info == nil {
		return detail, nil
	}
	if errScan := gconv.Scan(info, &detail.SellerOrderVo); errScan != nil {
		return nil, errScan
	}
	if errScan := gconv.Scan(detail.StateProcess, &detail.StateProcessVo); errScan != nil {
		return nil, errScan
	}

	// 补全商品基础表信息
	orderData, errOrderData := service.OrderData().Get(ctx, in.OrderId)
	if errOrderData != nil {
		return nil, errOrderData
	}
	detail.OrderRefundStatus = orderData.OrderRefundStatus
	detail.OrderReturnStatus = orderData.OrderReturnStatus
	detail.OrderShippingFee = orderData.OrderShippingFee

	orderBase, errOrderBase := service.OrderBase().Get(ctx, in.OrderId)
	if errOrderBase != nil {
		return nil, errOrderBase
	}
	detail.OrderProductAmount = orderBase.OrderProductAmount
	detail.OrderPaymentAmount = orderBase.OrderPaymentAmount
	detail.ReturnStateId = orderBase.ReturnStateId
	detail.SellerId = orderBase.SellerId
	//detail.SellerNickname = orderBase.SellerNickname
	detail.EmployeeId = orderBase.EmployeeId
	//detail.EmployeeNickname = orderBase.EmployeeNickname

	// 获取店铺信息
	if err := s.injectOrderItem(ctx, in, detail); err != nil {
		return nil, err
	}
	// 获取店铺信息
	if err := s.injectStore(ctx, in, detail); err != nil {
		return nil, err
	}
	// 获取付款信息
	if err := s.injectConsumeTrade(ctx, detail); err != nil {
		return nil, err
	}
	// 获取付款信息
	if err := s.injectRemainPayTime(ctx, detail); err != nil {
		return nil, err
	}
	//配送地址
	orderDeliveryAddress, errOrderDeliveryAddress := dao.OrderDeliveryAddress.Get(ctx, in.OrderId)
	if errOrderDeliveryAddress != nil {
		return nil, errOrderDeliveryAddress
	}
	if orderDeliveryAddress != nil {
		detail.Delivery = orderDeliveryAddress
	}

	//OrderStateLog
	orderStateLog, errOrderStateLog := service.OrderStateLog().Find(ctx, &do.OrderStateLogListInput{
		Where: do.OrderStateLog{OrderId: in.OrderId},
	})
	if errOrderStateLog != nil {
		return nil, errOrderStateLog
	}
	if len(orderStateLog) > 0 {
		detail.LogItems = orderStateLog
	}

	//OrderStateLog
	orderNote, errOrderNote := service.OrderNote().Find(ctx, &do.OrderNoteListInput{
		Where: do.OrderNote{ObjId: in.OrderId, NoteType: consts.NoteTypeOrderRemark},
	})
	if errOrderNote != nil {
		return nil, errOrderNote
	}
	if len(orderNote) > 0 {
		detail.OrderRemark = orderNote
	}

	orderNote, errOrderNote = service.OrderNote().Find(ctx, &do.OrderNoteListInput{
		Where: do.OrderNote{ObjId: in.OrderId, NoteType: consts.NoteTypeOrderMsg},
	})
	if errOrderNote != nil {
		return nil, errOrderNote
	}
	if len(orderNote) > 0 {
		detail.OrderMessage = orderNote
	}

	return detail, nil
}

// injectOrderItem 读取订单商品
func (s *SellerOrderDetailLogic) injectOrderItem(ctx context.Context, in *model.SellerOrderDetailInput, out *model.SellerOrderDetailVo) error {
	// 读取订单商品
	q := &model.SellerOrderItemInput{
		OrderId:          []string{out.OrderId},
		IsShowItemNumber: in.IsShowItemNumber,
	}
	if !g.IsEmpty(in.SelectOrderItemIds) {
		q.OrderItemId = in.SelectOrderItemIds
	}
	orderItem, errOrderItem := service.OrderItem().FindForSellerVo(ctx, q)
	if errOrderItem != nil {
		return errOrderItem
	}

	ids := make([]uint64, 0)
	for _, item := range orderItem {
		ids = append(ids, item.OrderItemId)
	}

	billItemMp, errBillItemMp := service.StockBill().GetSkuBillItemMp(ctx, ids)
	if errBillItemMp != nil {
		return errBillItemMp
	}
	LogisticsItemMp, errLogisticsItemMp := service.OrderLogistics().GetSkuLogisticsItemMp(ctx, ids)
	if errLogisticsItemMp != nil {
		return errLogisticsItemMp
	}
	for _, item := range orderItem {
		vo := &model.SellerOrderDetailItemVo{
			SellerOrderItemVo: *item,
			OrderIsOut:        out.OrderIsOut,
			BillItemQuantity:  0,
			OrderIsShipped:    out.OrderIsShipped,
			ShipItemQuantity:  0,
		}
		if billItem, ok := billItemMp[item.OrderItemId]; ok {
			for _, bill := range billItem {
				if model.StockStateEnum(bill.State) == consts.StockStateInvalid {
					continue
				}
				vo.BillItemQuantity, _ = decimal.NewFromFloat(vo.BillItemQuantity).Add(decimal.NewFromFloat(bill.BillItemQuantity)).Round(2).Float64()
			}
		}
		if logisticsItem, ok := LogisticsItemMp[item.OrderItemId]; ok {
			for _, logistics := range logisticsItem {
				if model.LogisticStateEnum(logistics.LogisticState) == consts.LogisticsStateCancel {
					continue
				}
				vo.ShipItemQuantity, _ = decimal.NewFromFloat(vo.ShipItemQuantity).Add(decimal.NewFromFloat(logistics.Quantity)).Float64()
			}
		}

		out.Items = append(out.Items, vo)
	}
	return nil
}

// injectStore 获取店铺信息
func (s *SellerOrderDetailLogic) injectStore(ctx context.Context, in *model.SellerOrderDetailInput, out *model.SellerOrderDetailVo) error {
	storeIds := make([]uint, 0, len(out.Items))
	storeIds = append(storeIds, out.BuyerStoreId, out.StoreId)

	storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}
	if _, ok := storeBaseMap[out.StoreId]; ok {
		out.SellerStore = storeBaseMap[out.StoreId]
	}
	if _, ok := storeBaseMap[out.BuyerStoreId]; ok {
		out.BuyerStore = storeBaseMap[out.BuyerStoreId]
	}
	if in.IsShowBuyerInfo {
		infoMp, errInfo := service.StoreInfo().GetStoreInfoVoMap(ctx, []uint{out.BuyerStoreId})
		if errInfo != nil {
			return errInfo
		}
		if _, ok := infoMp[out.BuyerStoreId]; ok {
			out.BuyerStoreInfo = infoMp[out.BuyerStoreId]
		}
	}
	return nil
}

// injectRemainPayTime 订单倒计时
func (s *SellerOrderDetailLogic) injectRemainPayTime(ctx context.Context, out *model.SellerOrderDetailVo) error {
	// 订单倒计时
	showCancelTime := service.ConfigBase().GetBool(ctx, "show_cancel_time", false)
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	if showCancelTime && orderAutoCancelTime > 0 && out.OrderStateId == consts.ORDER_STATE_WAIT_PAY {
		orderTime := out.CreatedAt
		orderTime = orderTime.Add(orderAutoCancelTime)
		n := time.Now()
		o := time.Date(
			orderTime.Year(),
			time.Month(orderTime.Month()),
			orderTime.Day(),
			orderTime.Hour(),
			orderTime.Minute(),
			orderTime.Second(),
			orderTime.Nanosecond(),
			n.Location(),
		)
		out.RemainPayTime = o.Unix() - n.Unix()
	}
	return nil
}

// injectConsumeTrade 获取付款信息
func (s *SellerOrderDetailLogic) injectConsumeTrade(ctx context.Context, out *model.SellerOrderDetailVo) error {
	//ConsumeTrade
	consumeTrades, errConsumeTrade := service.ConsumeTrade().Find(ctx, &model.ConsumeTradeListInput{Where: do.ConsumeTrade{OrderId: out.OrderId}})
	if errConsumeTrade != nil {
		return errConsumeTrade
	}
	consumeTradeMap := make(map[string]*entity.ConsumeTrade)
	for i := range consumeTrades {
		consumeTradeMap[consumeTrades[i].OrderId] = consumeTrades[i]
	}
	if _, ok := consumeTradeMap[out.OrderId]; ok {
		out.TradePaymentAmount = consumeTradeMap[out.OrderId].TradePaymentAmount
	}

	return nil
}

// GetDetailSku 读取订单商品
func (s *SellerOrderDetailLogic) GetDetailSku(ctx context.Context, in *model.SellerOrderDetailSkuInput) ([]*model.SellerOrderDetailItemVo, error) {
	out := make([]*model.SellerOrderDetailItemVo, 0)

	info, errOrderInfo := service.OrderInfo().Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return nil, errOrderInfo
	}
	if info == nil {
		return nil, errors.New("订单不存在")
	}

	// 读取订单商品
	orderItem, errOrderItem := service.OrderItem().FindForSellerVo(ctx, &model.SellerOrderItemInput{
		StoreId: in.StoreId,
		OrderId: []string{in.OrderId},
		//WarehouseId: in.WarehouseId,
	})
	if errOrderItem != nil {
		return nil, errOrderItem
	}

	ids := make([]uint64, 0)
	itemIds := make([]uint64, 0)
	for _, item := range orderItem {
		ids = append(ids, item.OrderItemId)
		itemIds = append(itemIds, item.ItemId)
	}

	billItemMp, errBillItemMp := service.StockBill().GetSkuBillItemMp(ctx, ids)
	if errBillItemMp != nil {
		return nil, errBillItemMp
	}
	LogisticsItemMp, errLogisticsItemMp := service.OrderLogistics().GetSkuLogisticsItemMp(ctx, ids)
	if errLogisticsItemMp != nil {
		return nil, errLogisticsItemMp
	}

	wh := make([]*entity.WarehouseItem, 0, 10)
	if !g.IsEmpty(in.WarehouseId) {
		errWh := dao.WarehouseItem.Ctx(ctx).WhereIn(dao.WarehouseItem.Columns().WarehouseId, in.WarehouseId).Scan(&wh)
		if errWh != nil {
			return nil, errWh
		}
	}

	for _, item := range orderItem {
		vo := &model.SellerOrderDetailItemVo{
			SellerOrderItemVo: *item,
			OrderIsOut:        info.OrderIsOut,
			BillItemQuantity:  0,
			OrderIsShipped:    info.OrderIsShipped,
			ShipItemQuantity:  0,
		}
		if billItem, ok := billItemMp[item.OrderItemId]; ok {
			for _, bill := range billItem {
				if model.StockStateEnum(bill.State) == consts.StockStateInvalid {
					continue
				}
				vo.BillItemQuantity, _ = decimal.NewFromFloat(vo.BillItemQuantity).Add(decimal.NewFromFloat(bill.BillItemQuantity)).Float64()
			}
		}
		if logisticsItem, ok := LogisticsItemMp[item.OrderItemId]; ok {
			for _, logistics := range logisticsItem {
				if model.LogisticStateEnum(logistics.LogisticState) == consts.LogisticsStateCancel {
					continue
				}
				vo.ShipItemQuantity, _ = decimal.NewFromFloat(vo.ShipItemQuantity).Add(decimal.NewFromFloat(logistics.Quantity)).Float64()
			}
		}
		for _, w := range wh {
			if uint64(w.ItemId) == item.ItemId {
				vo.WarehouseItem = w
				for _, u := range vo.ItemInfo.ItemUnit {
					if int64(w.UnitId) == u.UnitId {
						vo.WhItemQuantity, _ = decimal.NewFromFloat(vo.OrderItemQuantity).Mul(decimal.NewFromFloat(u.UnitRate)).Float64()
					}
				}
			}
		}

		out = append(out, vo)
	}
	return out, nil
}
