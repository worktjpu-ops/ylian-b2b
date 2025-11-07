package trade

import (
	"context"
	"errors"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type (
	pickItemByWh struct {
		model.PickingItem                         // 需要出库的商品
		WhAllQuantity     decimal.Decimal         // 需要使用的库存总数量
		WhQuantityMp      map[int]decimal.Decimal // 按仓库分组需要出库的商品
	}
	PickingLogic struct {
		skuNeedStockMp map[uint64]*model.PickingItem // 需要出库的商品
		orderItemMp    map[uint64]*entity.OrderItem  // 订单商品
		in             *model.OrderPickingInput
	}
)

func NewPickingLogic() *PickingLogic {
	return &PickingLogic{
		skuNeedStockMp: make(map[uint64]*model.PickingItem),
		orderItemMp:    make(map[uint64]*entity.OrderItem),
	}
}
func (t *PickingLogic) checkParams(ctx context.Context) error {
	if g.IsEmpty(t.in.OrderId) {
		return gerror.New("订单不能为空")
	}
	if g.IsEmpty(t.in.Items) {
		return gerror.New("出库商品不能为空")
	}
	for _, v := range t.in.Items {
		if g.IsEmpty(v.OrderItemId) {
			return gerror.New("出库商品不能为空")
		}
		if g.IsEmpty(v.BillItemQuantity) {
			return gerror.New("出库数量不能为空")
		}
		if decimal.NewFromFloat(v.BillItemPrice).LessThan(decimal.Zero) {
			return gerror.New("出库价格不能小于0")
		}
	}
	if t.in.WarehouseFlag && g.IsEmpty(t.in.WarehouseId) {
		return gerror.New("仓库不能为空")
	}

	if g.IsEmpty(t.in.StockBillDate) {
		return gerror.New("出库日期不能为空")
	}

	return nil
}
func (t *PickingLogic) Do(ctx context.Context, in *model.OrderPickingInput) (state uint, err error) {
	t.in = in

	state = consts.ORDER_PICKING_STATE_NO
	if err := t.checkParams(ctx); err != nil {
		return state, err
	}
	if err := t.dealOrderItemMp(ctx); err != nil {
		return state, err
	}
	if err := t.dealSkuNeedStockMp(ctx); err != nil {
		return state, err
	}

	for _, item := range t.in.Items {
		if decimal.NewFromFloat(item.BillItemPrice).LessThan(decimal.Zero) {
			return state, gerror.New("出库价格不能小于0")
		}
		if decimal.NewFromFloat(item.BillItemQuantity).LessThanOrEqual(decimal.Zero) {
			return state, gerror.New("出库数量不能小于0")
		}
		if v, ok := t.skuNeedStockMp[item.OrderItemId]; !ok {
			return state, gerror.New("订单不存在")
		} else {
			if decimal.NewFromFloat(item.BillItemQuantity).GreaterThan(decimal.NewFromFloat(v.BillItemQuantity)) {
				return state, gerror.New("出库数量超出订单范围")
			}
		}
	}
	if g.IsEmpty(t.in.Items) {
		return state, gerror.New("无待出库出库数据")
	}
	data, errPickListByWh := t.getPickListByWh(ctx, t.in.Items)
	if errPickListByWh != nil {
		return state, errPickListByWh
	}

	return t.doWTSPicking(ctx, data)
}
func (t *PickingLogic) doWTSPicking(ctx context.Context, in map[uint64]*pickItemByWh) (state uint, err error) {
	state = consts.ORDER_PICKING_STATE_NO

	data := make(map[int][]*model.PickingItem)
	for _, item := range in {

		for whId, quantity := range item.WhQuantityMp {
			if _, ok := data[whId]; !ok {
				data[whId] = make([]*model.PickingItem, 0)
			}
			data[whId] = append(data[whId], &model.PickingItem{
				OrderItemId:      item.OrderItemId,
				BillItemQuantity: quantity.InexactFloat64(),
				BillItemPrice:    item.BillItemPrice,
				BillItemRemark:   item.BillItemRemark,
			})
		}
	}

	for warehouseId, pickingItemList := range data {
		//出库单
		stockBillId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeOut)

		stockBill := do.StockBill{
			StockBillId:         stockBillId,
			StoreId:             t.in.StoreId,
			OrderId:             t.in.OrderId,
			BillTypeId:          t.in.BillTypeId,
			TransportTypeId:     t.in.TransportTypeId,
			WarehouseId:         warehouseId,
			EmployeeId:          t.in.SellerId,
			AdminId:             t.in.SellerId,
			StockBillOtherMoney: 0,
			StockBillAmount:     0, // 订单金额
			State:               consts.StockStateReview,
			BillRemark:          t.in.BillRemark,
			StockBillDate:       t.in.StockBillDate,
		}
		//单据金额
		stockBillAmount := decimal.NewFromFloat(0)
		for _, pickingItem := range pickingItemList {
			//单据商品小计
			billItemSubtotal := decimal.NewFromFloat(pickingItem.BillItemPrice).Mul(decimal.NewFromFloat(pickingItem.BillItemQuantity))

			orderItemId := pickingItem.OrderItemId
			stockBillItem := do.StockBillItem{
				StockBillId:           stockBill.StockBillId,
				StoreId:               stockBill.StoreId,
				OrderId:               stockBill.OrderId,
				OrderItemId:           orderItemId,
				State:                 stockBill.State,
				BillItemQuantity:      pickingItem.BillItemQuantity,
				BillItemUnitPrice:     pickingItem.BillItemPrice,
				WarehouseId:           stockBill.WarehouseId,
				WarehouseItemQuantity: 0,
				BillTypeId:            stockBill.BillTypeId,
				TransportTypeId:       stockBill.TransportTypeId,
				BillItemRemark:        pickingItem.BillItemRemark,
			}
			subtotal, _ := billItemSubtotal.Round(2).Float64()
			stockBillItem.BillItemSubtotal = subtotal
			stockBillAmount = stockBillAmount.Add(decimal.NewFromFloat(subtotal))
			// 获取订单商品信息
			orderItem, ok := t.orderItemMp[orderItemId]
			if !ok {
				return state, gerror.New("无订单商品信息")
			} else {
				stockBillItem.ProductId = orderItem.ProductId
				stockBillItem.ItemId = orderItem.ItemId
				stockBillItem.UnitId = orderItem.UnitId
				stockBillItem.ItemName = orderItem.ItemName
			}

			// 商品出库
			stockBillItem.BaseUnitId, stockBillItem.BaseUnitQuantity, err = t.skuPicking(ctx, orderItem, pickingItem.BillItemQuantity, warehouseId)
			if err != nil {
				return state, err
			}
			w, errWarehouseItem := dao.WarehouseItem.FindOne(ctx, nil, do.WarehouseItem{
				WarehouseId: warehouseId,
				ItemId:      orderItem.ItemId,
			})
			if errWarehouseItem != nil {
				return state, errWarehouseItem
			}
			stockBillItem.WarehouseItemQuantity = w.Quantity
			if _, errStockBillItemAdd := dao.StockBillItem.Add(ctx, &stockBillItem); errStockBillItemAdd != nil {
				return state, errStockBillItemAdd
			}
		}

		stockBill.StockBillAmount, _ = stockBillAmount.Round(2).Float64()
		if _, errStockBillAdd := dao.StockBill.Add(ctx, &stockBill); errStockBillAdd != nil {
			return state, errStockBillAdd
		}
		desc := fmt.Sprintf("新增销售出库单: %s", stockBillId)
		_ = service.LogAction().Success(ctx, consts.LogActAdd, consts.LogObjStock, desc, stockBillId)
	}

	//判断是否已经全部出库， 需要修改订单状态
	state = consts.ORDER_PICKING_STATE_PART
	if isAllPick, err := t.isSkuAllPick(ctx); err != nil {
		return state, err
	} else if isAllPick {
		state = consts.ORDER_PICKING_STATE_YES
	}

	_, errOrderInfo := dao.OrderInfo.Edit(ctx, t.in.OrderId, &do.OrderInfo{OrderIsOut: state})
	if errOrderInfo != nil {
		return state, errOrderInfo
	}

	return state, nil
}

// skuPicking 商品出库
func (t *PickingLogic) skuPicking(ctx context.Context, orderItem *entity.OrderItem, quantity float64, whId int) (id int64, num float64, baseUnit error) {
	// 商品出库
	base, unit, errUnit := service.OrderItem().GetSkuUnit(ctx, orderItem.OrderItemId, orderItem.UnitId)
	if errUnit != nil {
		return id, num, errUnit
	}
	num = quantity * unit.UnitRate
	res, errItemQuantity := dao.WarehouseItem.Ctx(ctx).
		Where(dao.WarehouseItem.Columns().ItemId, orderItem.ItemId).
		Where(dao.WarehouseItem.Columns().WarehouseId, whId).
		Decrement(dao.WarehouseItem.Columns().Quantity, num)
	if errItemQuantity != nil {
		return id, num, errItemQuantity
	}
	itemQuantityAffect, _ := res.RowsAffected()
	if itemQuantityAffect == 0 {
		return id, num, gerror.New("商品出库失败")
	}

	errItemQuantity = service.ProductItem().SkuPicking(ctx, orderItem.ItemId, num)
	if errItemQuantity != nil {
		return id, num, errItemQuantity
	}
	return base.UnitId, num, nil
}

// dealOrderItemMp 获取订单商品
func (t *PickingLogic) dealOrderItemMp(ctx context.Context) error {
	//订单商品
	orderItems, errOrderItem := dao.OrderItem.Find(ctx, &do.OrderItemListInput{Where: do.OrderItem{OrderId: t.in.OrderId}})
	if errOrderItem != nil {
		return errOrderItem
	}
	for _, orderItem := range orderItems {
		t.orderItemMp[orderItem.OrderItemId] = orderItem
	}
	return nil
}

// dealSkuNeedStockMp 获取需要出库的商品及数量
func (t *PickingLogic) dealSkuNeedStockMp(ctx context.Context) error {
	orderItemIds := make([]uint64, 0)
	for _, item := range t.in.Items {
		orderItemIds = append(orderItemIds, item.OrderItemId)
	}
	needStockList := make([]*model.PickingItem, 0, 10)
	err := dao.OrderItem.Ctx(ctx).As("oi").
		LeftJoin(
			dao.StockBillItem.Table(),
			"bi",
			fmt.Sprintf("oi.order_id = bi.order_id and oi.order_item_id = bi.order_item_id AND bi.transport_type_id = %d ", consts.StockOutSale),
		).
		Group("oi.order_item_id").
		Fields("oi.order_item_id, oi.order_item_quantity-COALESCE(sum(bi.bill_item_quantity),0) as bill_item_quantity").
		WhereIn("oi.order_id", t.in.OrderId).Scan(&needStockList)
	if err != nil {
		return err
	}
	isAllPick := true
	for _, item := range needStockList {
		if decimal.NewFromFloat(item.BillItemQuantity).GreaterThan(decimal.Zero) {
			isAllPick = false
		}
		t.skuNeedStockMp[item.OrderItemId] = item
	}
	if isAllPick {
		return gerror.New("该订单商品已全部出库")
	}
	return nil
}

// dealSkuNeedStockMp 获取需要出库的商品及数量
func (t *PickingLogic) isSkuAllPick(ctx context.Context) (bool, error) {
	needStockList := make([]*model.PickingItem, 0, 10)
	err := dao.OrderItem.Ctx(ctx).As("oi").
		LeftJoin(
			dao.StockBillItem.Table(),
			"bi",
			fmt.Sprintf("oi.order_id = bi.order_id and oi.order_item_id = bi.order_item_id AND bi.transport_type_id = %d ", consts.StockOutSale),
		).
		Group("oi.order_item_id").
		Fields("oi.order_item_id, oi.order_item_quantity-COALESCE(sum(bi.bill_item_quantity),0) as bill_item_quantity").
		WhereIn("oi.order_id", t.in.OrderId).Scan(&needStockList)
	if err != nil {
		return false, err
	}
	isAllPick := true
	for _, item := range needStockList {
		if decimal.NewFromFloat(item.BillItemQuantity).GreaterThan(decimal.Zero) {
			isAllPick = false
		}
	}
	return isAllPick, nil
}

// getPickListByWh 按照仓库分组
func (t *PickingLogic) getPickListByWh(ctx context.Context, billItemWaiting []*model.PickingItem) (map[uint64]*pickItemByWh, error) {

	wList, errWarehouseItem := t.getWhItemList(ctx, billItemWaiting)
	if errWarehouseItem != nil {
		return nil, errWarehouseItem
	}
	out := make(map[uint64]*pickItemByWh, 10)
	// 如果未指定仓库，就从所有仓库中取
	for _, item := range billItemWaiting {
		if orderItem, ok := t.orderItemMp[item.OrderItemId]; ok {
			itemId := orderItem.ItemId
			if _, ok2 := out[itemId]; !ok2 {
				out[itemId] = &pickItemByWh{
					PickingItem:  *item,
					WhQuantityMp: make(map[int]decimal.Decimal),
				}
			}
			// 尽量减实际库存
			for _, w := range wList {
				if uint64(w.ItemId) == itemId {
					if out[itemId].WhAllQuantity.GreaterThanOrEqual(decimal.NewFromFloat(out[itemId].BillItemQuantity)) {
						break
					}

					if decimal.NewFromFloat(w.Quantity).GreaterThanOrEqual(decimal.NewFromFloat(out[itemId].BillItemQuantity).Sub(out[itemId].WhAllQuantity)) {
						out[itemId].WhQuantityMp[w.WarehouseId] = decimal.NewFromFloat(out[itemId].BillItemQuantity).Sub(out[itemId].WhAllQuantity)
						out[itemId].WhAllQuantity = decimal.NewFromFloat(out[itemId].BillItemQuantity)
					} else if decimal.NewFromFloat(w.Quantity).GreaterThan(decimal.Zero) {
						out[itemId].WhQuantityMp[w.WarehouseId] = decimal.NewFromFloat(w.Quantity)
						out[itemId].WhAllQuantity = out[itemId].WhAllQuantity.Add(decimal.NewFromFloat(w.Quantity))
					} else if decimal.NewFromFloat(w.Quantity).LessThanOrEqual(decimal.Zero) {
						out[itemId].WhQuantityMp[w.WarehouseId] = decimal.NewFromFloat(out[itemId].BillItemQuantity).Sub(out[itemId].WhAllQuantity)
						out[itemId].WhAllQuantity = decimal.NewFromFloat(out[itemId].BillItemQuantity)
					}
				}
			}
			// 库存不够，负库存
			if len(out[itemId].WhQuantityMp) > 0 {
				if out[itemId].WhAllQuantity.LessThan(decimal.NewFromFloat(out[itemId].BillItemQuantity)) {
					for whId := range out[itemId].WhQuantityMp {
						out[itemId].WhQuantityMp[whId] = decimal.NewFromFloat(out[itemId].BillItemQuantity).Sub(out[itemId].WhAllQuantity)
						out[itemId].WhAllQuantity = decimal.NewFromFloat(out[itemId].BillItemQuantity)
						break
					}
				}
			} else {
				return nil, gerror.Newf("商品[%s]尚未入库，出库失败", orderItem.ItemName)
			}
			if out[itemId].WhAllQuantity.LessThan(decimal.NewFromFloat(out[itemId].BillItemQuantity)) {
				return nil, gerror.Newf("商品[%s]库存不足，出库失败", orderItem.ItemName)
			}
		} else {
			return nil, errors.New("商品不存在")
		}
	}

	return out, nil
}

// getWhItemList 获取商品库存信息
func (t *PickingLogic) getWhItemList(ctx context.Context, billItemWaiting []*model.PickingItem) ([]*entity.WarehouseItem, error) {
	itemIds := make([]uint64, 0)
	for _, item := range billItemWaiting {
		if v, ok := t.orderItemMp[item.OrderItemId]; ok {
			itemIds = append(itemIds, v.ItemId)
		}
	}
	q := &model.WarehouseItemListInput{}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: "wi." + dao.WarehouseItem.Columns().ItemId,
		Val:    array.ArrayUnique(itemIds),
		Symbol: ml.IN,
	})
	//q.Order = append(q.Order, &ml.BaseOrder{Sort: ml.ORDER_BY_DESC,
	//	Sidx: dao.WarehouseBase.Columns().IsDefault,
	//})
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.WarehouseItem.Columns().Quantity,
	})
	if t.in.WarehouseFlag {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: "wi." + dao.WarehouseItem.Columns().WarehouseId,
			Val:    t.in.WarehouseId,
			Symbol: ml.EQ,
		})
	}

	query := dao.WarehouseItem.Ctx(ctx).As("wi").
		InnerJoin(dao.WarehouseBase.Table(), "wb", "wb.id = wi.warehouse_id").Fields("wi.*")

	query = query.Where(q.Where).OmitNil()
	query = ml.BuildWhere(query, q.WhereLike, q.WhereExt)

	out := make([]*entity.WarehouseItem, 0)

	// 排序
	query = ml.BuildOrder(query, q.Sidx, q.Sort)
	if len(q.Order) > 0 {
		for _, it := range q.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}
