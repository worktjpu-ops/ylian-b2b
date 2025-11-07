package stock

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sStockBill struct{}

func init() {
	service.RegisterStockBill(NewStockBill())
}

func NewStockBill() *sStockBill {
	return &sStockBill{}
}

// Get 读取订单
func (s *sStockBill) Get(ctx context.Context, id any) (out *entity.StockBill, err error) {
	return dao.StockBill.Get(ctx, id)
}

// Find 查询数据
func (s *sStockBill) Find(ctx context.Context, in *model.StockBillListInput) (out []*entity.StockBill, err error) {
	out, err = dao.StockBill.Find(ctx, &in.BaseList, in.Where)

	return out, err
}

// Detail 查询数据
func (s *sStockBill) Detail(ctx context.Context, in *model.StockBillDetailInput) (out *model.StockBillDetailOutput, err error) {
	query := dao.StockBill.Filter(ctx, &in.BaseList, in.Where)
	// 对象转换
	err = query.Page(in.Page, in.Size).Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, gerror.New("单号不存在")
	}

	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		WhereIn(dao.WarehouseBase.Columns().Id, out.WarehouseId).
		Scan(&out.Warehouse)
	if err != nil {
		return nil, err
	}
	err = dao.StockBillItem.Ctx(ctx).Where(dao.StockBillItem.Columns().StockBillId, out.StockBillId).Scan(&out.Skus)
	if err != nil {
		return nil, err
	}
	itemId := gdb.ListItemValuesUnique(out.Skus, "ItemId")

	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Skus {
		spec, exists := specMap[uint64(item.ItemId)]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[uint64(item.ItemId)]
		if exists {
			for _, unit := range units {
				if unit.UnitId == item.UnitId {
					out.Skus[i].UnitName = unit.UnitName
				}
			}
		}
		out.Skus[i].SkuSpec = spec
		out.Skus[i].ItemUnit = units
	}
	return out, err
}

// List 分页读取
func (s *sStockBill) List(ctx context.Context, in *model.StockBillListInput) (out *model.StockBillListOutput, err error) {
	query := dao.StockBill.Filter(ctx, &in.BaseList, in.Where)
	query = query.WhereNot(dao.StockBill.Columns().State, consts.StockStateRemove)
	out = &model.StockBillListOutput{Page: in.Page, Size: in.Size}
	if in.StartTime != nil {
		query = query.WhereGTE(dao.StockBill.Columns().StockBillDate, in.StartTime)
	}
	if in.EndTime != nil {
		query = query.WhereLT(dao.StockBill.Columns().StockBillDate, in.EndTime)
	}
	if in.Search != "" {
		query = query.WhereLike(dao.StockBill.Columns().StockBillId, "%"+in.Search+"%")
	}
	err = query.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	warehouseId := gdb.ListItemValuesUnique(out.Items, "WarehouseId")
	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		WhereIn(dao.WarehouseBase.Columns().Id, warehouseId).
		Limit(len(warehouseId)).
		ScanList(&out.Items, "Warehouse", "id:WarehouseId")
	if err != nil {
		return nil, err
	}
	return out, err
}

// Add 新增,无检查，外边需要检查
func (s *sStockBill) Add(ctx context.Context, in *model.StockAddBillInput) (stockId string, err error) {
	if in.BillTypeId == consts.BillTypeIn {
		stockId = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeStock)
	} else if in.BillTypeId == consts.BillTypeOut {
		stockId = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeOut)
	} else if in.BillTypeId == consts.BillTypePo {
		stockId = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeStock)
		if in.TransportTypeId == consts.StockOutPoReturn {
			stockId = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeOut)
		}
	} else if in.BillTypeId == consts.BillTypeSo {
		stockId = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeStock)
	} else {
		return "", gerror.New("单据类型错误")
	}
	total := decimal.Zero
	newSkus := make([]*model.StockBillItemVo, 0, len(in.Skus))

	itemIds := make([]uint64, 0)
	for i := range in.Skus {
		itemSubtotal := decimal.NewFromFloat(in.Skus[i].BillItemUnitPrice).Mul(decimal.NewFromFloat(in.Skus[i].BillItemQuantity))
		total = total.Add(itemSubtotal)
		billItemSubtotal, _ := itemSubtotal.Float64()
		warehouseId := in.Skus[i].WarehouseId
		if in.Skus[i].WarehouseId == 0 {
			warehouseId = in.WarehouseId
		}
		newSkus = append(newSkus, &model.StockBillItemVo{
			StockBillId:       stockId,
			SupplierId:        in.SupplierId,
			StoreId:           in.StoreId,
			OrderId:           in.OrderId,
			OrderItemId:       in.Skus[i].OrderItemId,
			CategoryId:        in.Skus[i].CategoryId,
			ProductId:         in.Skus[i].ProductId,
			ItemId:            in.Skus[i].ItemId,
			UnitId:            in.Skus[i].UnitId,
			ItemName:          in.Skus[i].ItemName,
			BillItemQuantity:  in.Skus[i].BillItemQuantity,
			BillItemUnitPrice: in.Skus[i].BillItemUnitPrice,
			BillItemSubtotal:  billItemSubtotal,
			WarehouseId:       warehouseId,
			BillTypeId:        in.BillTypeId,
			TransportTypeId:   in.TransportTypeId,
			BillItemRemark:    in.Skus[i].BillItemRemark,
		})
		itemIds = append(itemIds, in.Skus[i].ItemId)
	}
	in.StockBillAmount, _ = total.Float64()
	in.StockBillId = stockId

	var w *entity.WarehouseBase
	err = dao.WarehouseBase.Ctx(ctx).Where(dao.WarehouseBase.Columns().Id, in.WarehouseId).Scan(&w)
	if err != nil || w == nil {
		return "", gerror.New("选择的仓库不存在")
	}
	var skus []*entity.ProductItem
	err = dao.ProductItem.Ctx(ctx).WhereIn(dao.ProductItem.Columns().ItemId, itemIds).Scan(&skus)
	if err != nil {
		return "", err
	}
	if len(skus) != len(in.Skus) {
		return "", gerror.New("请检查是否选择了不存在的商品")
	}
	skusMap := make(map[uint64]*entity.ProductItem)
	for i, item := range skus {
		skusMap[item.ItemId] = skus[i]
	}
	for i := range newSkus {
		if sku, ok := skusMap[in.Skus[i].ItemId]; ok {
			newSkus[i].ItemName = sku.ItemName
			newSkus[i].ProductId = sku.ProductId
		}
	}
	err = dao.StockBill.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		temp := &do.StockBill{}
		err = gconv.Scan(in, &temp)
		if err != nil {
			return err
		}
		_, addErr := dao.StockBill.Ctx(ctx).OmitNil().Insert(temp)
		if addErr != nil {
			return addErr
		}
		var billItem []*do.StockBillItem
		err = gconv.Scan(newSkus, &billItem)
		if err != nil {
			return err
		}
		_, err = dao.StockBillItem.Ctx(ctx).Data(billItem).FieldsEx(dao.StockBillItem.Columns().StockBillItemId).OmitNil().InsertAndGetId()
		if err != nil {
			return err
		}
		return nil
	})
	return stockId, err
}

type stockBill struct {
	ItemId        int64
	BillItem      *entity.StockBillItem
	UnitIds       []*entity.ProductItemUnit
	WarehouseItem *entity.WarehouseItem
	BaseUnitId    int64
	BaseQuantity  float64
}

func (s *stockBill) calculatePrice(reversal bool) {
	baseUnit := s.UnitIds[0]
	var rate float64 = 1
	for i := range s.UnitIds {
		if s.UnitIds[i].IsBase {
			baseUnit = s.UnitIds[i]
		}
		if s.UnitIds[i].UnitId == s.BillItem.UnitId {
			rate = s.UnitIds[i].UnitRate
		}
	}

	s.BaseUnitId = baseUnit.UnitId
	billItemQuantity := decimal.NewFromFloat(s.BillItem.BillItemQuantity)
	switch model.BillTypeEnum(s.BillItem.BillTypeId) {
	case consts.BillTypeIn, consts.BillTypePo:
		billItemQuantity = billItemQuantity.Abs()
		if model.TransportTypeEnum(s.BillItem.TransportTypeId) == consts.StockOutPoReturn {
			billItemQuantity = billItemQuantity.Abs().Neg()
		}
	case consts.BillTypeOut:
		billItemQuantity = billItemQuantity.Abs().Neg()
	case consts.BillTypeSo:
		billItemQuantity = billItemQuantity.Abs()
	default:
		panic("未知单据类型")
	}
	if reversal {
		billItemQuantity = billItemQuantity.Neg()
	}
	s.BaseQuantity, _ = billItemQuantity.Mul(decimal.NewFromFloat(rate)).Round(2).Float64()
	return
}

// AuditBill 审核
func (s *sStockBill) AuditBill(ctx context.Context, in *model.StockAuditBillInput) error {
	var bill *entity.StockBill
	err := dao.StockBill.Ctx(ctx).
		Fields(dao.StockBill.Columns().StockBillId,
			dao.StockBill.Columns().State,
			dao.StockBill.Columns().WarehouseId,
			dao.StockBill.Columns().StoreId,
			dao.StockBill.Columns().BillTypeId,
		).
		Where(dao.StockBill.Columns().StoreId, in.StoreId).
		Where(dao.StockBill.Columns().StockBillId, in.StockBillId).
		Scan(&bill)
	if err != nil || bill == nil {
		return gerror.New("库存单据不存在")
	}

	if model.StockStateEnum(bill.State) != consts.StockStateValid {
		return gerror.New("库存单据状态不是待审核状态")
	}
	return dao.StockBill.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		in.Bill = bill
		return s.UpdateQuantityWithBill(ctx, in)
	})
}

func (s *sStockBill) getBillSkus(ctx context.Context, stockBillId string) (sBill []*stockBill, err error) {
	var (
		warehouseItem    []*entity.WarehouseItem
		warehouseItemMap = make(map[string]*entity.WarehouseItem)
	)

	err = dao.StockBillItem.Ctx(ctx).Where(do.StockBillItem{StockBillId: stockBillId}).ScanList(&sBill, "BillItem")
	if err != nil {
		return nil, err
	}
	if len(sBill) == 0 {
		return nil, gerror.New("库存单据明细不存在")
	}
	items := gdb.ListItemValuesUnique(sBill, "BillItem", "ItemId")
	warehouseId := gdb.ListItemValuesUnique(sBill, "BillItem", "WarehouseId")

	err = dao.WarehouseItem.Ctx(ctx).
		WhereIn(dao.WarehouseItem.Columns().ItemId, items).
		WhereIn(dao.WarehouseItem.Columns().WarehouseId, warehouseId).
		Scan(&warehouseItem)
	for i := range warehouseItem {
		warehouseItemMap[fmt.Sprintf("%d-%d", warehouseItem[i].WarehouseId, warehouseItem[i].ItemId)] = warehouseItem[i]
	}
	if err != nil {
		return nil, err
	}

	for i := range sBill {
		sBill[i].ItemId = sBill[i].BillItem.ItemId
		wItem, exist := warehouseItemMap[fmt.Sprintf("%d-%d", sBill[i].BillItem.WarehouseId, sBill[i].ItemId)]
		if exist {
			sBill[i].WarehouseItem = wItem
		}
	}

	err = dao.ProductItemUnit.Ctx(ctx).
		WhereIn(dao.ProductItemUnit.Columns().ItemId, items).
		ScanList(&sBill, "UnitIds", "item_id:ItemId")

	return
}

func (s *sStockBill) UpdateQuantityWithBill(ctx context.Context, in *model.StockAuditBillInput) (err error) {
	var (
		sBill               []*stockBill
		updateBillItem      = make([]*do.StockBillItem, 0)
		updateProductItem   = make([]*do.ProductItem, 0)
		insertWarehouseItem = make([]*do.WarehouseItem, 0)
		updateWarehouseItem = make([]*do.WarehouseItem, 0)
	)

	sBill, err = s.getBillSkus(ctx, in.Bill.StockBillId)
	if err != nil {
		return err
	}

	for _, item := range sBill {
		item.calculatePrice(in.Reversal)
		billItem := &do.StockBillItem{
			StockBillItemId:       item.BillItem.StockBillItemId,
			State:                 in.State,
			WarehouseItemQuantity: item.BillItem.BillItemQuantity,
			BaseUnitId:            item.BaseUnitId,
			BaseUnitQuantity:      item.BaseQuantity,
		}
		updateProductItem = append(updateProductItem, &do.ProductItem{
			ItemId:       item.ItemId,
			ItemQuantity: gdb.Raw(fmt.Sprintf("%s + %f", dao.ProductItem.Columns().ItemQuantity, item.BaseQuantity)),
		})

		if item.WarehouseItem == nil {
			insertWarehouseItem = append(insertWarehouseItem, &do.WarehouseItem{
				ProductId:   item.BillItem.ProductId,
				UnitId:      item.BaseUnitId,
				ItemId:      item.BillItem.ItemId,
				CategoryId:  item.BillItem.CategoryId,
				WarehouseId: in.Bill.WarehouseId,
				Cost:        item.BillItem.BillItemUnitPrice, // todo 成本
				Quantity:    item.BaseQuantity,
				StoreId:     in.Bill.StoreId,
			})
			updateBillItem = append(updateBillItem, billItem)
			continue
		}
		billItem.WarehouseItemQuantity, _ = decimal.NewFromFloat(item.WarehouseItem.Quantity).Add(decimal.NewFromFloat(item.BaseQuantity)).Float64()
		updateBillItem = append(updateBillItem, billItem)
		updateWarehouseItem = append(updateWarehouseItem, &do.WarehouseItem{
			Id:       item.WarehouseItem.Id,
			Quantity: billItem.WarehouseItemQuantity,
		})
	}

	data := &do.StockBill{
		State: in.State,
	}
	if in.EmployeeId > 0 {
		data.EmployeeId = in.EmployeeId
	}
	_, err = dao.StockBill.Edit(ctx, in.Bill.StockBillId, data)
	if err != nil {
		return err
	}

	_, err = dao.StockBillItem.Ctx(ctx).OnConflict(dao.StockBillItem.Columns().StockBillItemId).Save(updateBillItem)
	if err != nil {
		return err
	}
	insertWarehouseItem = append(insertWarehouseItem, updateWarehouseItem...)
	_, err = dao.WarehouseItem.Ctx(ctx).OnConflict(dao.WarehouseItem.Columns().Id).Save(insertWarehouseItem)
	if err != nil {
		return err
	}
	for i := range updateProductItem {
		_, err = dao.ProductItem.Ctx(ctx).
			Where(dao.ProductItem.Columns().ItemId, updateProductItem[i].ItemId).
			Update(updateProductItem[i])
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *sStockBill) MakeAsState(ctx context.Context, in *model.StockBillMakeAsInput) (stockId string, err error) {
	if in.State == consts.StockStateRemove {
		row, err := dao.StockBill.EditWhere(ctx, nil, do.StockBill{
			State: consts.StockStateRemove,
		}, do.StockBill{
			StockBillId: in.StockId,
			StoreId:     in.StoreId,
			State:       consts.StockStateValid,
		})
		if err != nil {
			return "", err
		}
		if row == 0 {
			return "", gerror.New("数据不存在,请刷新后重试")
		}
		_, err = dao.StockBillItem.EditWhere(ctx, nil, do.StockBillItem{
			State: consts.StockStateRemove,
		}, do.StockBillItem{
			StockBillId: in.StockId,
			StoreId:     in.StoreId,
			State:       consts.StockStateValid,
		})
		if err != nil {
			return "", err
		}
	}
	if in.State == consts.StockStateInvalid {
		err = dao.StockBill.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			stock, err := dao.StockBill.FindOne(ctx, nil, do.StockBill{
				StockBillId: in.StockId,
				StoreId:     in.StoreId,
				BillTypeId:  []any{consts.BillTypeOut, consts.BillTypeIn},
				State:       []any{consts.StockStateValid, consts.StockStateReview},
			})
			if err != nil {
				return err
			}
			if stock == nil {
				return gerror.New("数据不存在,请刷新后重试")
			}
			if model.StockStateEnum(stock.State) == consts.StockStateReview {
				return s.UpdateQuantityWithBill(ctx, &model.StockAuditBillInput{
					StockBillId: in.StockId,
					Bill:        stock,
					StoreId:     in.StoreId,
					State:       consts.StockStateInvalid,
					Reversal:    true,
				})
			}

			_, err = dao.StockBill.Edit(ctx, stock.StockBillId, do.StockBill{State: consts.StockStateInvalid})
			if err != nil {
				return err
			}
			_, err = dao.StockBillItem.EditWhere(ctx, nil, do.StockBillItem{
				State: consts.StockStateInvalid,
			}, do.StockBillItem{
				StockBillId: in.StockId,
				StoreId:     in.StoreId,
				State:       consts.StockStateValid,
			})

			return nil
		})
	}
	return in.StockId, err
}

// Edit 编辑
func (s *sStockBill) Edit(ctx context.Context, in *do.StockBill) (affected int64, err error) {
	_, err = dao.StockBill.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sStockBill) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.StockBill.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// GetSkuBillItemMp 读取订单发货记录
func (s *sStockBill) GetSkuBillItemMp(ctx context.Context, orderItemIds []uint64) (map[uint64][]*entity.StockBillItem, error) {
	res, err := dao.StockBillItem.Find(ctx, nil, do.StockBillItem{
		OrderItemId: orderItemIds,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[uint64][]*entity.StockBillItem)
	for _, item := range res {
		if _, ok := out[item.OrderItemId]; !ok {
			out[item.OrderItemId] = make([]*entity.StockBillItem, 0)
		}
		out[item.OrderItemId] = append(out[item.OrderItemId], item)
	}
	return out, nil
}

// GetOrderStockList 分页读取
func (s *sStockBill) GetOrderStockList(ctx context.Context, in *model.OrderStockListInput) (out []*model.OrderStockListOutput, err error) {
	q := &model.StockBillListInput{
		Where: do.StockBill{
			StoreId: in.StoreId,
			OrderId: in.OrderId,
			//BillTypeId:      consts.BillTypeOut,
			TransportTypeId: consts.StockOutSale,
		},
	}
	if !g.IsEmpty(in.StockBillId) {
		q.Where.StockBillId = in.StockBillId
	}
	stocks, errStock := s.Find(ctx, q)
	if errStock != nil {
		return nil, errStock
	}
	out = make([]*model.OrderStockListOutput, 0)
	for _, stock := range stocks {
		out = append(out, &model.OrderStockListOutput{
			StockBill: *stock,
			List:      make([]*model.OrderStockListVo, 0),
		})
	}
	if err = s.injectOrderStockList(ctx, in, out); err != nil {
		return nil, err
	}

	if err = s.injectExtra(ctx, in, out); err != nil {
		return nil, err
	}
	for _, item := range out {
		total := decimal.NewFromFloat(item.StockBill.StockBillAmount).Add(decimal.NewFromFloat(item.OrderShippingFee))
		item.PayableAmount, _ = total.Float64()
	}
	return out, nil
}

func (s *sStockBill) injectExtra(ctx context.Context, in *model.OrderStockListInput, out []*model.OrderStockListOutput) error {
	whIds := make([]int64, 0, len(out))
	for _, stock := range out {
		whIds = append(whIds, stock.WarehouseId)
	}
	warehouseBase, errW := dao.WarehouseBase.Find(ctx, nil, &do.WarehouseBase{Id: whIds})
	if errW != nil {
		return errW
	}
	for _, item := range out {
		for _, w := range warehouseBase {
			if item.WarehouseId == w.Id {
				item.Warehouse = w
				break
			}
		}
	}
	filter := dao.WarehouseItem.Filter(ctx, nil)
	for i := range out {
		filter = filter.WhereOr(filter.Builder().Where(do.WarehouseItem{WarehouseId: out[i].WarehouseId,
			ItemId: gdb.ListItemValuesUnique(out[i].List, "ItemId")}))
	}
	var warehouseItems []*entity.WarehouseItem
	err := filter.Scan(&warehouseItems)
	if err != nil {
		return err
	}
	warehouseItemId2Item := make(map[string]*entity.WarehouseItem)
	for _, item := range warehouseItems {
		warehouseItemId2Item[fmt.Sprintf("%d:%d", item.WarehouseId, item.ItemId)] = item
	}
	for _, item := range out {
		for i, l := range item.List {
			w, ok := warehouseItemId2Item[fmt.Sprintf("%d:%d", l.WarehouseId, l.ItemId)]
			if ok {
				item.List[i].WarehouseItem = w
			}
		}
	}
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
func (s *sStockBill) injectOrderStockList(ctx context.Context, in *model.OrderStockListInput, out []*model.OrderStockListOutput) error {
	q := &ml.BaseList{}
	if !g.IsEmpty(in.StockBillId) {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.StockBillItem.Columns().StockBillId,
			Val:    in.StockBillId,
			Symbol: ml.EQ,
		})
	}
	list, errList := dao.StockBillItem.Find(ctx, q, do.StockBillItem{
		OrderId: in.OrderId,
		StoreId: in.StoreId,
	})
	if errList != nil {
		return errList
	}

	if len(list) == 0 {
		return nil
	}

	orderItemIds := make([]uint64, 0, 10)
	for _, item := range list {
		orderItemIds = append(orderItemIds, item.OrderItemId)
	}

	orderItem, errOrderItem := service.OrderItem().FindForSellerVo(ctx, &model.SellerOrderItemInput{
		OrderItemId:      orderItemIds,
		IsShowItemNumber: in.IsShowItemNumber,
	})
	if errOrderItem != nil {
		return errOrderItem
	}

	stickMap := make(map[string][]*model.OrderStockListVo)
	billIds := make([]string, 0)
	for _, item := range list {
		billIds = append(billIds, item.StockBillId)
		if _, ok := stickMap[item.StockBillId]; !ok {
			stickMap[item.StockBillId] = make([]*model.OrderStockListVo, 0)
		}
		vo := &model.OrderStockListVo{
			StockBillItem: *item,
		}

		for _, order := range orderItem {
			if item.OrderItemId == order.OrderItemId {
				vo.OrderItem = order
				break
			}
		}
		stickMap[item.StockBillId] = append(stickMap[item.StockBillId], vo)
	}

	logistics, errOrderLogistics := service.OrderLogistics().Find(ctx, &do.OrderLogisticsListInput{
		Where: do.OrderLogistics{
			StockBillId: billIds,
		},
	})
	if errOrderLogistics != nil {
		return errOrderLogistics
	}
	for _, item := range out {
		if _, ok := stickMap[item.StockBillId]; ok {
			item.List = stickMap[item.StockBillId]
		}

		for _, l := range logistics {
			if item.StockBillId == l.StockBillId {
				item.LogisticId = l.LogisticId
			}
		}
	}
	return nil
}

// GetOrderStockDetail 分页读取
func (s *sStockBill) GetOrderStockDetail(ctx context.Context, in *model.OrderStockListInput) (out *model.OrderStockListOutput, err error) {
	list, err := s.GetOrderStockList(ctx, in)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}
