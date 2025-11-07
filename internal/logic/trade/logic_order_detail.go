package trade

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
)

type OrderDetailLogic struct{}

func NewOrderDetailLogic() *OrderDetailLogic {
	return &OrderDetailLogic{}
}

// Do 读取订单
func (s *OrderDetailLogic) Do(ctx context.Context, orderId string) (detail *model.BuyerOrderDetailVo, err error) {
	list, errList := NewOrderListLogic().Do(ctx, &model.BuyerOrderListInput{
		OrderId: []string{orderId},
	})
	if errList != nil {
		return nil, errList
	}
	detail = &model.BuyerOrderDetailVo{
		BuyerOrderVo: model.BuyerOrderVo{
			Items: make([]*model.BuyerOrderItemVo, 0),
		},
		Delivery: &entity.OrderDeliveryAddress{},
		//Logistics:    make([]*entity.OrderLogistics, 0),
		Logistics:    make([]*model.BuyerOrderLogistics, 0),
		ConsumeTrade: &entity.ConsumeTrade{},
		LogItems:     make([]*entity.OrderStateLog, 0),
		OrderMessage: make([]*entity.OrderNote, 0),
	}
	if len(list.Items) == 0 {
		return detail, nil
	}
	detail.BuyerOrderVo = *list.Items[0]

	//配送地址
	orderDeliveryAddress, errOrderDeliveryAddress := dao.OrderDeliveryAddress.Get(ctx, orderId)
	if errOrderDeliveryAddress != nil {
		return nil, errOrderDeliveryAddress
	}
	if orderDeliveryAddress != nil {
		detail.Delivery = orderDeliveryAddress
	}
	//物流记录
	orderLogistics, errOrderLogistics := dao.OrderLogistics.Find(ctx, &do.OrderLogisticsListInput{Where: do.OrderLogistics{OrderId: orderId}})
	if errOrderLogistics != nil {
		return nil, errOrderLogistics
	}
	orderItemLogistics, errOrderItemLogistics := dao.OrderLogisticsItem.Find(ctx, &do.OrderLogisticsItemListInput{Where: do.OrderLogisticsItem{OrderId: orderId}})
	if errOrderItemLogistics != nil {
		return nil, errOrderItemLogistics
	}
	mpLogisticIds := make(map[string][]*entity.OrderLogisticsItem)
	for _, item := range orderItemLogistics {
		mpLogisticIds[item.LogisticId] = append(mpLogisticIds[item.LogisticId], item)
	}
	if len(orderLogistics) > 0 {
		errScan := gconv.Scan(orderLogistics, &detail.Logistics)
		if errScan != nil {
			return nil, errScan
		}
		for i := range detail.Logistics {
			detail.Logistics[i].Items = mpLogisticIds[detail.Logistics[i].LogisticId]
		}
	}
	//售后服务
	for i := range detail.Items {
		// 是否可以退货
		detail.Items[i].IfReturn = detail.Items[i].OrderItemQuantity > detail.Items[i].OrderItemReturnNum && s.ifReturn(detail.OrderStateId, detail.OrderIsPaid)
	}

	//ConsumeTrade
	consumeTrades, errConsumeTrade := dao.ConsumeTrade.Find(ctx, nil, &do.ConsumeTrade{OrderId: orderId})
	if errConsumeTrade != nil {
		return nil, errConsumeTrade
	}
	if len(consumeTrades) > 0 {
		detail.ConsumeTrade = consumeTrades[0]
	}

	//OrderStateLog
	orderStateLog, errOrderStateLog := service.OrderStateLog().Find(ctx, &do.OrderStateLogListInput{
		Where: do.OrderStateLog{OrderId: orderId},
	})
	if errOrderStateLog != nil {
		return nil, errOrderStateLog
	}
	if len(orderStateLog) > 0 {
		detail.LogItems = orderStateLog
	}

	orderNote, errOrderNote := service.OrderNote().Find(ctx, &do.OrderNoteListInput{
		Where: do.OrderNote{ObjId: orderId, NoteType: consts.NoteTypeOrderMsg},
	})
	if errOrderNote != nil {
		return nil, errOrderNote
	}
	if len(orderNote) > 0 {
		detail.OrderMessage = orderNote
	}

	return detail, nil
}

// ifReturn 是否可以退款
func (s *OrderDetailLogic) ifReturn(orderStateId uint, orderIsPaid uint) bool {
	orderStates := []uint{
		consts.ORDER_STATE_PICKING,
		consts.ORDER_STATE_WAIT_SHIPPING,
		consts.ORDER_STATE_SHIPPED,
		consts.ORDER_STATE_RECEIVED,
		consts.ORDER_STATE_FINISH,
		consts.ORDER_STATE_WAIT_REVIEW,
		consts.ORDER_STATE_WAIT_FINANCE_REVIEW,
	}
	return array.InArray(orderStates, orderStateId) && orderIsPaid == consts.ORDER_PAID_STATE_YES
}
