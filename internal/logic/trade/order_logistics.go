package trade

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
)

type sOrderLogistics struct{}

func init() {
	service.RegisterOrderLogistics(NewOrderLogistics())
}

func NewOrderLogistics() *sOrderLogistics {
	return &sOrderLogistics{}
}

// Get 读取订单
func (s *sOrderLogistics) Get(ctx context.Context, id any) (out *entity.OrderLogistics, err error) {
	var list []*entity.OrderLogistics
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条订单
func (s *sOrderLogistics) Gets(ctx context.Context, id any) (list []*entity.OrderLogistics, err error) {
	list, err = dao.OrderLogistics.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderLogistics) Find(ctx context.Context, in *do.OrderLogisticsListInput) (out []*entity.OrderLogistics, err error) {
	out, err = dao.OrderLogistics.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderLogistics) List(ctx context.Context, in *do.OrderLogisticsListInput) (out *do.OrderLogisticsListOutput, err error) {
	out, err = dao.OrderLogistics.List(ctx, in)

	return out, err
}

// Add 新增出货单
func (s *sOrderLogistics) Add(ctx context.Context, in *model.OrderLogisticAddInput) error {
	errTX := dao.OrderLogistics.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		return NewLogisticShippingLogic().CreateLogistic(ctx, in)
	})

	return errTX
}

// Shipping 出货单发货
func (s *sOrderLogistics) Shipping(ctx context.Context, in *model.OrderLogisticShippingInput) error {
	info, errOrderInfo := dao.OrderInfo.Get(ctx, in.OrderId)
	if errOrderInfo != nil {
		return errOrderInfo
	}
	if info == nil {
		return gerror.NewCode(code.OrderNoExists)
	}

	errTX := dao.OrderLogistics.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		state, errDoReviewShipping := NewLogisticShippingLogic().Shipping(ctx, in)
		if errDoReviewShipping != nil {
			return errDoReviewShipping
		}
		if state == consts.ORDER_SHIPPED_STATE_YES {
			//获取订单的下一条状态
			nextOrderStateId, errNextOrderStateId := service.OrderInfo().GetNextOrderStateId(ctx, info)
			if errNextOrderStateId != nil {
				return errNextOrderStateId
			}

			//当前状态可能为待配货，下一个状态为代发货，则直接更改为已发货。
			if nextOrderStateId == consts.ORDER_STATE_WAIT_SHIPPING {
				nextOrderStateId = consts.ORDER_STATE_SHIPPED
			}

			_, errEditNextState := service.Order().EditNextState(ctx, in.OrderId, info.OrderStateId, nextOrderStateId, in.LogisticsRemark)

			if errEditNextState != nil {
				return errEditNextState
			}
		} else {
			return s.addOrderStateLog(ctx, in.OrderId, info.OrderStateId, info.OrderStateId, in.LogisticsRemark)
		}
		return nil
	})

	return errTX
}
func (s *sOrderLogistics) addOrderStateLog(ctx context.Context, orderId string, orderStateId uint, nextOrderStateId uint, orderStateNote string) error {
	user := service.BizCtx().GetUser(ctx)

	var userId uint
	var userAccount string

	if user != nil {
		userId = service.BizCtx().GetUser(ctx).UserId
		userAccount = service.BizCtx().GetUser(ctx).UserAccount
	}

	//添加日志
	_, err := dao.OrderStateLog.Add(ctx, &do.OrderStateLog{
		OrderId:         orderId,
		OrderStateId:    nextOrderStateId,
		OrderStatePreId: orderStateId,
		UserId:          userId,
		UserAccount:     userAccount,
		OrderStateNote:  orderStateNote,
		OrderStateTime:  gtime.Now(),
	})

	return err
}

// Remove 删除多条记录模式
func (s *sOrderLogistics) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderLogistics.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetSkuLogisticsItemMp 获取订单出货单商品信息
func (s *sOrderLogistics) GetSkuLogisticsItemMp(ctx context.Context, orderItemIds []uint64) (map[uint64][]*entity.OrderLogisticsItem, error) {
	res, err := dao.OrderLogisticsItem.Find(ctx, &do.OrderLogisticsItemListInput{
		Where: do.OrderLogisticsItem{
			OrderItemId: orderItemIds,
		},
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uint64][]*entity.OrderLogisticsItem)
	for _, item := range res {
		id := uint64(item.OrderItemId)
		if _, ok := out[id]; !ok {
			out[id] = make([]*entity.OrderLogisticsItem, 0)
		}
		out[id] = append(out[id], item)
	}
	return out, nil
}

// GetDetail 获取详情
func (s *sOrderLogistics) GetDetail(ctx context.Context, in *model.LogisticListInput) (out *model.LogisticListOutput, err error) {
	logistics, errLogistics := s.GetList(ctx, in)
	if errLogistics != nil {
		return nil, errLogistics
	}
	if len(logistics) > 0 {
		out = logistics[0]
	}
	return out, nil
}

// GetList 分页读取
func (s *sOrderLogistics) GetList(ctx context.Context, in *model.LogisticListInput) (out []*model.LogisticListOutput, err error) {
	q := &do.OrderLogisticsListInput{
		Where: do.OrderLogistics{
			OrderId: in.OrderId,
			StoreId: in.StoreId,
		},
	}
	if !g.IsEmpty(in.LogisticId) {
		q.Where.LogisticId = in.LogisticId
	}
	logistics, errLogistics := s.Find(ctx, q)
	if errLogistics != nil {
		return nil, errLogistics
	}
	out = make([]*model.LogisticListOutput, 0)
	for _, l := range logistics {
		vo := &model.LogisticListOutput{
			OrderLogistics: *l,
			List:           make([]*model.LogisticListVo, 0),
		}
		if err := gconv.Scan(l.Other, &vo.LogisticsInfo); err != nil {
			return nil, err
		}
		out = append(out, vo)
	}
	if err = s.injectLogisticItemList(ctx, in, out); err != nil {
		return nil, err
	}
	if err = s.injectExtra(ctx, in, out); err != nil {
		return nil, err
	}
	for _, item := range out {
		total := decimal.NewFromFloat(item.OrderShippingFee)
		for _, v := range item.List {
			total = total.Add(decimal.NewFromFloat(v.Quantity).Mul(decimal.NewFromFloat(v.OrderItem.OrderItemSalePrice)))
		}
		item.PayableAmount, _ = total.Float64()
	}

	return out, nil
}

func (s *sOrderLogistics) injectExpressBase(ctx context.Context, in *model.LogisticListInput, out []*model.LogisticListOutput) error {
	eIds := make([]int, 0, 10)
	for _, item := range out {
		eIds = append(eIds, item.ExpressId)
	}
	list, errExpressBase := service.ExpressBase().Find(ctx, &do.ExpressBaseListInput{
		Where: do.ExpressBase{
			ExpressId: eIds,
		},
	})
	if errExpressBase != nil {
		return errExpressBase
	}
	for _, item := range out {
		for _, express := range list {
			if item.ExpressId == int(express.ExpressId) {
				item.ExpressBase = express
				break
			}
		}
	}
	return nil
}
func (s *sOrderLogistics) injectLogisticItemList(ctx context.Context, in *model.LogisticListInput, out []*model.LogisticListOutput) error {
	list, errList := dao.OrderLogisticsItem.Find(ctx, &do.OrderLogisticsItemListInput{
		Where: do.OrderLogisticsItem{
			OrderId: in.OrderId,
			StoreId: in.StoreId,
		},
	})
	if errList != nil {
		return errList
	}

	if len(list) == 0 {
		return nil
	}

	orderItemId := make([]uint64, 0, 10)
	for _, item := range list {
		orderItemId = append(orderItemId, uint64(item.OrderItemId))
	}

	orderItem, errOrderItem := service.OrderItem().FindForSellerVo(ctx, &model.SellerOrderItemInput{
		OrderItemId:      orderItemId,
		IsShowItemNumber: in.IsShowItemNumber,
	})
	if errOrderItem != nil {
		return errOrderItem
	}

	mp := make(map[string][]*model.LogisticListVo)
	for _, item := range list {
		if _, ok := mp[item.LogisticId]; !ok {
			mp[item.LogisticId] = make([]*model.LogisticListVo, 0)
		}
		vo := &model.LogisticListVo{
			OrderLogisticsItem: *item,
		}

		for _, order := range orderItem {
			if item.OrderItemId == int64(order.OrderItemId) {
				vo.OrderItem = order
				break
			}
		}
		mp[item.LogisticId] = append(mp[item.LogisticId], vo)
	}
	for _, item := range out {
		if _, ok := mp[item.LogisticId]; ok {
			item.List = mp[item.LogisticId]
		}
	}
	return nil
}
func (s *sOrderLogistics) injectExtra(ctx context.Context, in *model.LogisticListInput, out []*model.LogisticListOutput) error {
	if in.IsShowDelivery {
		//配送地址
		orderDeliveryAddress, errOrderDeliveryAddress := dao.OrderDeliveryAddress.Get(ctx, in.OrderId)
		if errOrderDeliveryAddress != nil {
			return errOrderDeliveryAddress
		}
		for _, item := range out {
			item.Delivery = orderDeliveryAddress
		}
	}
	if in.IsShowBuyerStore && len(out) > 0 && len(out[0].List) > 0 {
		storeBaseMap, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, []uint{out[0].List[0].OrderItem.BuyerStoreId})
		if errStoreBase != nil {
			return errStoreBase
		}
		for _, item := range out {
			if _, ok := storeBaseMap[item.List[0].OrderItem.BuyerStoreId]; ok {
				item.BuyerStore = storeBaseMap[item.List[0].OrderItem.BuyerStoreId]
			}
		}
	}
	return nil
}
func (s *sOrderLogistics) GetShippingAddressBySku(ctx context.Context, orderItemIds []int64) ([]*model.LogisticsAddress, error) {
	out := make([]*model.LogisticsAddress, 0)

	wList := make([]*entity.WarehouseBase, 0)
	q := dao.OrderItem.Ctx(ctx).As("oi").InnerJoin(dao.WarehouseItem.Table(), "wi", "wi.item_id=oi.item_id").
		Fields("wi.warehouse_id")
	err := dao.WarehouseBase.Ctx(ctx).WhereIn(dao.WarehouseBase.Columns().Id, q).Order("is_default desc").Scan(&wList)
	if err != nil {
		return nil, err
	}
	for _, w := range wList {
		if w.Enable == 0 || w.Address == "" {
			continue
		}
		out = append(out, &model.LogisticsAddress{
			AddressType: consts.LogisticsAddressTypeShipping,
			Name:        w.Contact,
			Intl:        "+86",
			Mobile:      w.Phone,
			Telephone:   "",
			ProvinceId:  w.ProvinceId,
			Province:    w.Province,
			CityId:      w.CityId,
			City:        w.City,
			CountyId:    w.CountyId,
			County:      w.County,
			Address:     w.Address,
			Postalcode:  "",
		})
	}
	return out, nil
}
