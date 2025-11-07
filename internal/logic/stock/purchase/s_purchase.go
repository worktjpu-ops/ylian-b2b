package purchase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sPurchase struct {
}

func init() {
	service.RegisterPurchase(NewsPurchase())
}

func NewsPurchase() *sPurchase {
	return &sPurchase{}
}

func (s *sPurchase) List(ctx context.Context, in *model.PurchaseListInput) (out *model.PurchaseListOutput, err error) {
	out = &model.PurchaseListOutput{Items: make([]*model.PurchaseListVo, 0), Page: in.Page, Size: in.Size}
	query := dao.SupplierOrder.Filter(ctx, &in.BaseList, in.Where)
	if in.Search != "" {
		query = query.WhereLike(dao.SupplierOrder.Columns().OrderId, "%"+in.Search+"%")
	}
	err = query.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}
	warehouseId := gdb.ListItemValuesUnique(out.Items, "WarehouseId")
	err = dao.WarehouseBase.Ctx(ctx).WhereIn(dao.WarehouseBase.Columns().Id, warehouseId).
		ScanList(&out.Items, "Warehouse", "id:WarehouseId")
	if err != nil {
		return nil, err
	}
	return
}

func (s *sPurchase) Create(ctx context.Context, in *model.PurchaseCreateInput) (out *model.PurchaseCreateOutput, err error) {
	// 检查供应商
	supplier, err := dao.Supplier.FindOne(ctx, nil, &do.Supplier{SupplierId: in.SupplierId, StoreId: in.StoreId})
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, gerror.New("请选择正确的供应商")
	}
	// 检查仓库
	if in.WarehouseId > 0 {
		var warehouse *entity.WarehouseBase
		warehouse, err = dao.WarehouseBase.FindOne(ctx, nil, &do.WarehouseBase{Id: in.WarehouseId, StoreId: in.StoreId})
		if err != nil {
			return nil, err
		}
		if warehouse == nil {
			return nil, gerror.New("请选择正确的仓库")
		}
	}
	// 检查商品
	itemIds := gdb.ListItemValuesUnique(in.Skus, "ItemId")
	err = dao.ProductItem.Ctx(ctx).Where(dao.ProductItem.Columns().StoreId, in.StoreId).
		Fields(
			dao.ProductItem.Columns().ProductId,
			dao.ProductItem.Columns().ItemId,
			dao.ProductItem.Columns().ItemName,
			dao.ProductItem.Columns().CategoryId,
		).
		WhereIn(dao.ProductItem.Columns().ItemId, itemIds).
		ScanList(&in.Skus, "OriginItem", "item_id:ItemId")
	if err != nil {
		return nil, err
	}
	orderId := service.NumberSeq().GenSeqNo(ctx, consts.SeqStockPurchase)
	if in.OrderType == consts.PurchaseOrderReturn {
		orderId = service.NumberSeq().GenSeqNo(ctx, consts.SeqStockPurchaseReturn)
	}
	supplierOrderItems := make([]*do.SupplierOrderItem, 0)
	totalAmount := decimal.Zero
	var title []string
	for _, sku := range in.Skus {
		if sku.OriginItem == nil {
			return nil, gerror.New("请选择正确的商品")
		}
		itemAmount := decimal.NewFromFloat(sku.Quantity).Mul(decimal.NewFromFloat(sku.UnitPrice)).Round(2)
		totalAmount = totalAmount.Add(itemAmount)
		orderItemAmount, _ := itemAmount.Float64()
		title = append(title, sku.OriginItem.ItemName)
		supplierOrderItems = append(supplierOrderItems, &do.SupplierOrderItem{
			OrderId:             orderId,
			SupplierId:          in.SupplierId,
			StoreId:             in.StoreId,
			ProductId:           sku.OriginItem.ProductId,
			ItemId:              sku.OriginItem.ItemId,
			ItemName:            sku.OriginItem.ItemName,
			UnitId:              sku.UnitId,
			CategoryId:          sku.OriginItem.CategoryId,
			UnitPrice:           sku.UnitPrice,
			SalePrice:           orderItemAmount,
			Quantity:            sku.Quantity,
			SignPendingQuantity: sku.Quantity,
			Amount:              orderItemAmount,
			Remark:              sku.Remark,
			OrderType:           in.OrderType,
		})
	}
	orderAmount, _ := totalAmount.Float64()
	supplyOrder := do.SupplierOrder{
		OrderId:        orderId,
		OrderTitle:     s.getOrderTitle(title, 50),
		OrderTime:      gtime.Now(),
		OrderAmount:    orderAmount,
		Enable:         true,
		State:          consts.SupplyOrderStateValid,
		PayState:       consts.ORDER_PAID_STATE_NO,
		WarehouseState: consts.WarehouseStateNo,
		UserId:         in.UserId,
		StoreId:        in.StoreId,
		SupplierId:     supplier.SupplierId,
		SupplierName:   supplier.Name,
		WarehouseId:    in.WarehouseId,
		Remark:         in.Remark,
		OrderType:      in.OrderType,
		//Province:       nil,
		//City:           nil,
		//County:         nil,
		//ProvinceId:     nil,
		//CityId:         nil,
		//CountyId:       nil,
	}
	if in.DeliveryTime != nil && !in.DeliveryTime.IsZero() {
		supplyOrder.DeliveryTime = in.DeliveryTime
	}
	err = dao.SupplierOrder.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, orderErr := dao.SupplierOrder.Add(ctx, &supplyOrder)
		if orderErr != nil {
			return orderErr
		}
		_, orderItemErr := dao.SupplierOrderItem.Save(ctx, supplierOrderItems)
		if orderItemErr != nil {
			return orderItemErr
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &model.PurchaseCreateOutput{OrderId: orderId}, nil
}

func (s *sPurchase) getOrderTitle(items []string, length int) string {
	orderTitle := strings.Join(items, "|")
	runes := []rune(orderTitle)
	if len(runes) > length {
		return string(runes[:length])
	}
	return orderTitle
}

func (s *sPurchase) Detail(ctx context.Context, in *model.PurchaseDetailInput) (out *model.PurchaseDetailOutput, err error) {
	err = dao.SupplierOrder.Ctx(ctx).Where(in.Where).Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, gerror.New("订单不存在")
	}
	err = dao.SupplierOrderItem.Ctx(ctx).Where(do.SupplierOrderItem{OrderId: out.OrderId}).Scan(&out.Skus)
	if err != nil {
		return nil, err
	}

	err = dao.WarehouseBase.Ctx(ctx).
		Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name, dao.WarehouseBase.Columns().Number).
		WhereIn(dao.WarehouseBase.Columns().Id, out.WarehouseId).
		Scan(&out.Warehouse)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	err = dao.Supplier.Ctx(ctx).WhereIn(dao.Supplier.Columns().SupplierId, out.SupplierId).Scan(&out.Supplier)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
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
		spec, exists := specMap[item.ItemId]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[item.ItemId]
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

	return out, nil
}

func (s *sPurchase) Audit(ctx context.Context, in *model.PurchaseAuditInput) error {
	order, err := dao.SupplierOrder.FindOne(ctx, nil, &do.SupplierOrder{
		OrderId: in.OrderId,
		StoreId: in.StoreId,
		State:   consts.SupplyOrderStateValid,
	})
	if err != nil {
		return err
	}
	if order == nil {
		return gerror.New("订单不存在")
	}
	_, err = dao.SupplierOrder.Edit(ctx, order.PriId, &do.SupplierOrder{State: consts.SupplyOrderStateReview})
	if err != nil {
		return err
	}

	return nil
}

func (s *sPurchase) SignToStock(ctx context.Context, in *model.PurchaseSignStockInput) (out *model.PurchaseSignStockOutput, err error) {
	out = &model.PurchaseSignStockOutput{OrderId: in.OrderId}
	order, err := dao.SupplierOrder.FindOne(ctx, nil, &do.SupplierOrder{
		OrderId: in.OrderId,
		StoreId: in.StoreId,
		State:   consts.SupplyOrderStateReview,
	})
	if err != nil {
		return nil, err
	}
	if order == nil || order.WarehouseState == consts.WarehouseStateYes {
		return nil, gerror.New("订单不存在")
	}
	orderItem, err := dao.SupplierOrderItem.Find(ctx, nil, &do.SupplierOrderItem{
		OrderId: in.OrderId,
	})
	orderItemMap := make(map[uint64]*entity.SupplierOrderItem, len(orderItem))
	stockItem := make([]*model.StockBillItemVo, 0, len(in.Skus))
	updateItems := make([]*do.SupplierOrderItem, 0, len(in.Skus))
	for i := range orderItem {
		orderItemMap[orderItem[i].ItemId] = orderItem[i]
	}
	for _, skus := range in.Skus {
		item, exist := orderItemMap[skus.ItemId]
		if !exist {
			return nil, gerror.Newf("商品不存在: %d", skus.ItemId)
		}
		if skus.Quantity > item.SignPendingQuantity {
			return nil, gerror.Newf("商品[%s]已经签收完成", item.ItemName)
		}
		stockItem = append(stockItem, &model.StockBillItemVo{
			ItemId:            item.ItemId,
			UnitId:            item.UnitId,
			CategoryId:        item.CategoryId,
			BillItemQuantity:  skus.Quantity,
			BillItemUnitPrice: item.UnitPrice,
			BillItemRemark:    skus.Remark,
		})
		updateItems = append(updateItems, &do.SupplierOrderItem{
			OrderItemId:         item.OrderItemId,
			SignQuantity:        skus.Quantity,
			SignPendingQuantity: skus.Quantity,
		})
	}
	transportTypeId := consts.StockInPurchase
	if in.OrderType == consts.PurchaseOrderReturn {
		transportTypeId = consts.StockOutPoReturn
	}
	stockIn := &model.StockAddBillInput{
		WarehouseId:     in.WarehouseId,
		SupplierId:      order.SupplierId,
		StoreId:         in.StoreId,
		BillTypeId:      consts.BillTypePo,
		AdminId:         in.UserId,
		State:           consts.StockStateValid,
		TransportTypeId: transportTypeId,
		StockBillSrcId:  order.OrderId,
		OrderId:         order.OrderId,
		Skus:            stockItem,
		StockBillDate:   gtime.Now(),
	}
	_signQuantity := dao.SupplierOrderItem.Columns().SignQuantity
	_SignPendingQuantity := dao.SupplierOrderItem.Columns().SignPendingQuantity
	duplicate := g.Map{
		_signQuantity:        gdb.Raw(fmt.Sprintf(`%s.%s + EXCLUDED.%s`, dao.SupplierOrderItem.Table(), _signQuantity, _signQuantity)),
		_SignPendingQuantity: gdb.Raw(fmt.Sprintf(`%s.%s - EXCLUDED.%s`, dao.SupplierOrderItem.Table(), _SignPendingQuantity, _SignPendingQuantity)),
	}
	err = dao.SupplierOrderItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		out.StockId, err = service.StockBill().Add(ctx, stockIn)
		if err != nil {
			return err
		}
		err = service.StockBill().AuditBill(ctx, &model.StockAuditBillInput{
			StockBillId: out.StockId,
			StoreId:     in.StoreId,
			EmployeeId:  in.UserId,
			State:       consts.StockStateReview,
		})
		if err != nil {
			return err
		}

		_, err = dao.SupplierOrderItem.Ctx(ctx).
			OnConflict(dao.SupplierOrderItem.Columns().OrderItemId).
			OnDuplicate(duplicate).
			OmitNil().
			Save(updateItems)
		if err != nil {
			return err
		}
		updateState := &do.SupplierOrder{WarehouseState: consts.WarehouseStatePart}
		count, err := dao.SupplierOrderItem.Filter(ctx, nil, &do.SupplierOrderItem{
			StoreId: in.StoreId,
			OrderId: order.OrderId,
		}).WhereGT(dao.SupplierOrderItem.Columns().SignPendingQuantity, 0).Count()
		if err != nil {
			return err
		}
		if count == 0 {
			updateState.WarehouseState = consts.WarehouseStateYes
			updateState.State = consts.SupplyOrderStateFinish
		}
		_, err = dao.SupplierOrder.EditWhere(ctx, nil, updateState, &do.SupplierOrder{OrderId: in.OrderId})
		if err != nil {
			return err
		}
		return nil
	})

	return
}

func (s *sPurchase) BillRecords(ctx context.Context, in *model.PurchaseBillInput) (out *model.PurchaseBillOutput, err error) {
	var subSupplier *gdb.Model
	if in.Search != "" {
		subSupplier = dao.Supplier.Ctx(ctx).
			Fields(dao.Supplier.Columns().SupplierId).
			WhereLike(dao.Supplier.Columns().Name, "%"+in.Search+"%")
	}

	queue := dao.StockBill.Filter(ctx, &in.BaseList, in.Where)
	if in.TimeRange.StartTime != nil {
		queue = queue.WhereGTE(dao.StockBill.Columns().UpdatedAt, in.TimeRange.StartTime)
	}
	if in.TimeRange.EndTime != nil {
		queue = queue.WhereLT(dao.StockBill.Columns().UpdatedAt, in.TimeRange.EndTime)
	}
	if subSupplier != nil {
		queue = queue.WhereIn(dao.StockBill.Columns().SupplierId, subSupplier)
	}
	out = &model.PurchaseBillOutput{Items: make([]*model.PurchaseBillVo, 0), Page: in.Page, Size: in.Size}
	err = queue.ScanAndCount(&out.Items, &out.Records, false)
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}
	stockId := gdb.ListItemValuesUnique(out.Items, "StockBillId")
	err = dao.StockBillItem.Filter(ctx, nil, &do.StockBillItem{StockBillId: stockId}).
		ScanList(&out.Items, "Skus", "stock_bill_id:StockBillId")
	if err != nil {
		return nil, err
	}
	warehouseId := gdb.ListItemValuesUnique(out.Items, "WarehouseId")
	err = dao.WarehouseBase.Ctx(ctx).WhereIn(dao.WarehouseBase.Columns().Id, warehouseId).
		ScanList(&out.Items, "Warehouse", "id:WarehouseId")
	if err != nil {
		return nil, err
	}
	itemId := gdb.ListItemValuesUnique(out.Items, "Skus", "ItemId")
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Items {
		for j, skus := range item.Skus {
			spec, exists := specMap[uint64(skus.ItemId)]
			if !exists {
				spec = make([]*model.ISpecVo, 0)
			}
			out.Items[i].Skus[j].SkuSpec = spec
			out.Items[i].Skus[j].ItemUnit = productUnits[uint64(skus.ItemId)]
		}
	}
	return
}
