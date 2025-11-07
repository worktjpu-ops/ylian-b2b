package trade

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type OrderListLogic struct{}

func NewOrderListLogic() *OrderListLogic {
	return &OrderListLogic{}
}
func (s *OrderListLogic) buildQuery(ctx context.Context, in *model.BuyerOrderListInput) *do.OrderInfoListInput {
	//修正 待配货和代发货 为同一种状态查询
	req := &do.OrderInfoListInput{
		BaseList: in.BaseList,
	}
	if !g.IsEmpty(in.OrderStateId) {
		orderStateId := make([]uint, 0, len(in.OrderStateId))
		for i := range in.OrderStateId {
			if in.OrderStateId[i] == consts.ORDER_STATE_WAIT_SHIPPING || in.OrderStateId[i] == consts.ORDER_STATE_PICKING {
				orderStateId = append(orderStateId, consts.ORDER_STATE_PICKING, consts.ORDER_STATE_WAIT_SHIPPING)
			} else {
				orderStateId = append(orderStateId, in.OrderStateId[i])
			}
		}
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.OrderInfo.Columns().OrderStateId,
			Val:    in.OrderStateId,
			Symbol: ml.IN,
		})
	}
	if in.BuyerStoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.OrderInfo.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.EQ,
		})
	}
	if in.StoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.OrderInfo.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(in.OrderId) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.OrderInfo.Columns().OrderId,
			Val:    in.OrderId,
			Symbol: ml.IN,
		})
	}
	if in.Search != "" {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder().
					WhereOr(
						q.Builder().WhereLike(dao.OrderInfo.Columns().OrderId, "%"+in.Search+"%"),
					).
					WhereOr(
						q.Builder().WhereLike(dao.OrderInfo.Columns().OrderTitle, "%"+in.Search+"%"),
					)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.OrderInfo.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: dao.OrderInfo.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	if !g.IsEmpty(in.ReturnStateId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				subReturn := dao.OrderBase.Ctx(ctx).
					Fields(dao.OrderBase.Columns().OrderId).
					WhereIn(dao.OrderBase.Columns().ReturnStateId, in.ReturnStateId)
				m := q.Builder().WhereIn(dao.OrderInfo.Columns().OrderId, subReturn)

				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	return req
}

// Do H5订单列表
func (s *OrderListLogic) Do(ctx context.Context, in *model.BuyerOrderListInput) (out *model.BuyerOrderListOutput, err error) {

	orderInfoList, errOrderInfo := service.OrderInfo().List(ctx, s.buildQuery(ctx, in))
	if errOrderInfo != nil {
		return nil, errOrderInfo
	}
	if orderInfoList.Items == nil {
		return nil, nil
	}
	if errScan := gconv.Scan(orderInfoList, &out); errScan != nil {
		return nil, errScan
	}

	if out.Records == 0 {
		return out, nil
	}
	// 查询订单Id列表
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}

	// 补全商品基础表信息
	orderDataList, errOrderData := service.OrderData().Gets(ctx, orderIds)
	if errOrderData != nil {
		return nil, errOrderData
	}
	orderDataMp := make(map[string]*entity.OrderData)
	for i := range orderDataList {
		orderDataMp[orderDataList[i].OrderId] = orderDataList[i]
	}
	orderBaseList, errOrderBase := service.OrderBase().Gets(ctx, orderIds)
	if errOrderBase != nil {
		return nil, errOrderBase
	}
	orderBaseMp := make(map[string]*entity.OrderBase)
	for i := range orderBaseList {
		orderBaseMp[orderBaseList[i].OrderId] = orderBaseList[i]
	}

	// 读取订单商品
	orderItem, errOrderItem := service.OrderItem().FindForBuyerVo(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: orderIds}})
	if errOrderItem != nil {
		return nil, errOrderItem
	}
	orderItemMap := make(map[string][]*model.BuyerOrderItemVo)
	for _, item := range orderItem {
		orderItemMap[item.OrderId] = append(orderItemMap[item.OrderId], item)
	}
	// 获取店铺信息
	if err := s.injectStore(ctx, out); err != nil {
		return nil, err
	}
	// 获取发票
	if err := s.injectInvoiceFlag(ctx, out); err != nil {
		return nil, err
	}
	// 获取付款信息
	if err := s.injectConsumeTrade(ctx, out); err != nil {
		return nil, err
	}
	// 获取付款信息
	if err := s.injectPayOnLineDiscount(ctx, out); err != nil {
		return nil, err
	}

	for _, vo := range out.Items {
		typeId, channel, errConfig := service.StoreConfig().GetPaymentType(ctx, &model.StoreConfigInput{
			MyStoreId:       vo.StoreId,
			CustomerStoreId: vo.BuyerStoreId,
		})
		if errConfig != nil {
			return nil, gerror.New("获取支付方式错误")
		}
		vo.SupportPaymentType = typeId
		vo.SupportPaymentChannel = channel

		if _, ok := orderBaseMp[vo.OrderId]; ok {
			vo.OrderProductAmount = orderBaseMp[vo.OrderId].OrderProductAmount
			vo.OrderPaymentAmount = orderBaseMp[vo.OrderId].OrderPaymentAmount
			vo.CurrencyId = orderBaseMp[vo.OrderId].CurrencyId
			vo.CurrencySymbolLeft = orderBaseMp[vo.OrderId].CurrencySymbolLeft
			vo.OrderTime = orderBaseMp[vo.OrderId].OrderTime
			vo.ReturnStateId = orderBaseMp[vo.OrderId].ReturnStateId
		} else {
			return nil, gerror.New("订单商品信息不存在")
		}
		if _, ok := orderDataMp[vo.OrderId]; ok {

			vo.OrderReturnStatus = orderDataMp[vo.OrderId].OrderReturnStatus
			vo.OrderRefundStatus = orderDataMp[vo.OrderId].OrderRefundStatus
		} else {
			return nil, gerror.New("订单商品信息不存在")
		}
		// 订单SKU
		if _, ok := orderItemMap[vo.OrderId]; ok {
			vo.Items = orderItemMap[vo.OrderId]
		} else {
			return nil, gerror.New("订单商品信息不存在")
		}
		vo.IfBuyerCancel = service.OrderInfo().IfCancel(ctx, vo.OrderStateId)
	}

	// 订单倒计时
	if err := s.injectRemainPayTime(ctx, out); err != nil {
		return nil, err
	}
	return out, err
}

// injectRemainPayTime 订单倒计时
func (s *OrderListLogic) injectRemainPayTime(ctx context.Context, out *model.BuyerOrderListOutput) error {
	// 订单倒计时
	showCancelTime := service.ConfigBase().GetBool(ctx, "show_cancel_time", false)
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	for _, vo := range out.Items {
		if showCancelTime && orderAutoCancelTime > 0 && vo.OrderStateId == consts.ORDER_STATE_WAIT_PAY {
			orderTime := vo.OrderTime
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
			vo.RemainPayTime = o.Unix() - n.Unix()
		}
	}
	return nil
}

// injectConsumeTrade 获取付款信息
func (s *OrderListLogic) injectConsumeTrade(ctx context.Context, out *model.BuyerOrderListOutput) error {
	// 查询订单Id列表
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}
	//ConsumeTrade
	consumeTrades, errConsumeTrade := service.ConsumeTrade().Find(ctx, &model.ConsumeTradeListInput{Where: do.ConsumeTrade{OrderId: orderIds}})
	if errConsumeTrade != nil {
		return errConsumeTrade
	}
	consumeTradeMap := make(map[string]*entity.ConsumeTrade)
	for i := range consumeTrades {
		consumeTradeMap[consumeTrades[i].OrderId] = consumeTrades[i]
	}
	for _, vo := range out.Items {
		if _, ok := consumeTradeMap[vo.OrderId]; ok {
			vo.TradePaymentAmount = consumeTradeMap[vo.OrderId].TradePaymentAmount
		} else {
			return gerror.New("订单商品信息不存在")
		}
	}

	return nil
}

// injectInvoiceFlag 获取发票
func (s *OrderListLogic) injectInvoiceFlag(ctx context.Context, out *model.BuyerOrderListOutput) error {
	// 查询订单Id列表
	orderIds := make([]string, 0, len(out.Items))
	for i := range out.Items {
		orderIds = append(orderIds, out.Items[i].OrderId)
	}
	// 判断是否有订单Id
	orderInvoiceList, errOrderInvoice := dao.OrderInvoice.FindKeyMap(ctx, dao.OrderInvoice.Columns().OrderId, &do.OrderInvoiceListInput{
		Where: do.OrderInvoice{OrderId: orderIds},
	})
	if errOrderInvoice != nil {
		return errOrderInvoice
	}

	for _, vo := range out.Items {
		for m := range orderInvoiceList {
			if orderInvoiceList[m].String() == vo.OrderId {
				vo.InvoiceFlag = true
			}
		}
	}

	return nil
}

// injectStore 获取店铺信息
func (s *OrderListLogic) injectStore(ctx context.Context, out *model.BuyerOrderListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].BuyerStoreId, out.Items[i].StoreId)
	}

	storeBases, errStoreBase := dao.StoreBase.Find(ctx, &model.StoreBaseListInput{Where: do.StoreBase{StoreId: storeIds}})
	if errStoreBase != nil {
		return errStoreBase
	}
	storeBaseMap := make(map[uint]model.StoreBaseVo)
	for i := range storeBases {
		vo := model.StoreBaseVo{}
		if errScan := gconv.Scan(storeBases[i], &vo); errScan != nil {
			return errScan
		}
		storeBaseMap[storeBases[i].StoreId] = vo
	}

	for _, vo := range out.Items {
		if _, ok := storeBaseMap[vo.StoreId]; ok {
			vo.Store = storeBaseMap[vo.StoreId]
		} else {
			return gerror.New("订单商品信息不存在")
		}
		if _, ok := storeBaseMap[vo.BuyerStoreId]; ok {
			vo.BuyerStore = storeBaseMap[vo.BuyerStoreId]
		} else {
			return gerror.New("订单商品信息不存在")
		}
	}

	return nil
}

// injectPayOnLineDiscount 获取店铺现金支付折扣
func (s *OrderListLogic) injectPayOnLineDiscount(ctx context.Context, out *model.BuyerOrderListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))
	for i := range out.Items {
		storeIds = append(storeIds, out.Items[i].StoreId)
	}

	payActivity, errPayActivity := dao.StorePayActivity.Find(ctx, &do.StorePayActivityListInput{Where: do.StorePayActivity{StoreId: storeIds}})
	if errPayActivity != nil {
		return errPayActivity
	}

	for _, vo := range out.Items {
		vo.PayOnLineDiscount = 100
		for m := range payActivity {
			if payActivity[m].StoreId == vo.StoreId {
				vo.PayOnLineDiscount = payActivity[m].CashDiscount
			}
		}
	}

	return nil
}
