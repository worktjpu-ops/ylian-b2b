package purchase

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

func (s *sPurchase) StatLastProductList(ctx context.Context, in *model.PurchaseStatLastProductListInput) (out *model.PurchaseStatLastProductListOutput, err error) {
	out = &model.PurchaseStatLastProductListOutput{Items: make([]*model.PurchaseStatLastProductListItem, 0), Size: in.Size, Page: in.Page}

	subQuery := dao.SupplierOrderItem.Filter(ctx, &in.BaseList, in.Where).
		Fields(
			dao.SupplierOrderItem.Columns().ProductId,
			dao.SupplierOrderItem.Columns().ItemId,
			dao.SupplierOrderItem.Columns().UnitId,
			dao.SupplierOrderItem.Columns().SupplierId,
			dao.SupplierOrderItem.Columns().UnitPrice,
			gdb.Raw(`ROW_NUMBER() OVER (PARTITION BY "item_id", unit_id, supplier_id ORDER BY created_at DESC) AS rn`),
		)

	err = dao.SupplierOrderItem.DB().Model("? AS price_surge", subQuery).Safe().Ctx(ctx).Fields(
		dao.SupplierOrderItem.Columns().ProductId,
		dao.SupplierOrderItem.Columns().ItemId,
		dao.SupplierOrderItem.Columns().UnitId,
		dao.SupplierOrderItem.Columns().SupplierId,
		gdb.Raw(`ARRAY_AGG(unit_price ORDER BY rn) AS recent_prices`),
		gdb.Raw(`MAX(unit_price) AS max_price`),
		gdb.Raw(`MIN(unit_price) AS min_price`),
		gdb.Raw(`AVG(unit_price) AS avg_price`),
	).
		Where("rn <= ?", in.LastPrice).
		Group(dao.SupplierOrderItem.Columns().ProductId, dao.SupplierOrderItem.Columns().ItemId, dao.SupplierOrderItem.Columns().UnitId, dao.SupplierOrderItem.Columns().SupplierId).
		Page(in.Page, in.Size).
		ScanAndCount(&out.Items, &out.Records, false)
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}

	supplierId := gdb.ListItemValuesUnique(out.Items, "SupplierId")
	err = dao.Supplier.Ctx(ctx).
		WhereIn(dao.Supplier.Columns().SupplierId, supplierId).
		Limit(len(supplierId)).
		ScanList(&out.Items, "Supplier", "supplier_id:SupplierId")
	if err != nil {
		return nil, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemId).
		Limit(len(itemId)).
		ScanList(&out.Items, "ProductItem", "item_id:ItemId")
	if err != nil {
		return nil, err
	}
	err = dao.ProductSpuGroup.JoinGroup(ctx, gdb.ListItemValuesUnique(out.Items, "ProductId")).
		ScanList(&out.Items, "ProductGroup", "product_id:ProductId")
	if err != nil {
		return nil, err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Items {
		spec, exists := specMap[item.ProductItem.ItemId]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[item.ProductItem.ItemId]
		if !exists {
			units = make([]*model.ProductItemUnitVo, 0)
		}
		out.Items[i].SkuSpec = spec
		out.Items[i].ItemUnit = units
	}
	return
}

func (s *sPurchase) StatOrderProductSummary(ctx context.Context, in *model.PurchaseStatOrderProductSummaryInput) (out *model.PurchaseStatOrderProductSummaryOutput, err error) {
	query := dao.SupplierOrderItem.Filter(ctx, &in.BaseList, in.Where)
	whereOrderCount, argsOrderCount := dao.SupplierOrderItem.Ctx(ctx).Builder().
		Where(dao.SupplierOrderItem.Columns().OrderType, consts.PurchaseOrder).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := dao.SupplierOrderItem.Ctx(ctx).Builder().
		Where(dao.SupplierOrderItem.Columns().OrderType, consts.PurchaseOrderReturn).
		Build()
	query = query.Fields(
		fmt.Sprintf("COUNT(DISTINCT %s) AS order_count", dao.SupplierOrderItem.Columns().OrderId),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS item_quantity_count", dao.SupplierOrderItem.Columns().Quantity, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS item_quantity_return_count", dao.SupplierOrderItem.Columns().Quantity, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.SupplierOrderItem.Columns().Amount, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.SupplierOrderItem.Columns().Amount, whereOrderReturnCount),
	)
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return &model.PurchaseStatOrderProductSummaryOutput{}, nil
	}
	out.TotalItemQuantity, _ = decimal.NewFromFloat(out.ItemQuantityCount).Sub(decimal.NewFromFloat(out.ItemQuantityReturnCount)).Float64()
	out.TotalAmount, _ = decimal.NewFromFloat(out.TotalOrderAmount).Sub(decimal.NewFromFloat(out.TotalOrderReturnAmount)).Float64()
	return
}

func (s *sPurchase) StatOrderProductList(ctx context.Context, in *model.PurchaseStatOrderProductListInput) (out *model.PurchaseStatOrderProductListOutput, err error) {
	out = &model.PurchaseStatOrderProductListOutput{Items: make([]*model.PurchaseStatOrderProductListItem, 0), Size: in.Size, Page: in.Page}

	query := dao.SupplierOrderItem.Filter(ctx, &in.BaseList, in.Where)

	out.Records, err = query.Count()
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	err = query.Page(in.Page, in.Size).Scan(&out.Items)
	if err != nil {
		return nil, err
	}

	supplierId := gdb.ListItemValuesUnique(out.Items, "SupplierId")
	err = dao.Supplier.Ctx(ctx).
		WhereIn(dao.Supplier.Columns().SupplierId, supplierId).
		Limit(len(supplierId)).
		ScanList(&out.Items, "Supplier", "supplier_id:SupplierId")
	if err != nil {
		return nil, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemId).
		Limit(len(itemId)).
		ScanList(&out.Items, "ProductItem", "item_id:ItemId")
	if err != nil {
		return nil, err
	}
	err = dao.ProductSpuGroup.JoinGroup(ctx, gdb.ListItemValuesUnique(out.Items, "ProductId")).
		ScanList(&out.Items, "ProductGroup", "product_id:ProductId")
	if err != nil {
		return nil, err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Items {
		spec, exists := specMap[item.ProductItem.ItemId]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[item.ProductItem.ItemId]
		if !exists {
			units = make([]*model.ProductItemUnitVo, 0)
		}
		out.Items[i].SkuSpec = spec
		out.Items[i].ItemUnit = service.ProductItemUnit().GetSkuUnitDefault(units)
	}
	return
}

func (s *sPurchase) StatOrderSupplierSummary(ctx context.Context, in *model.PurchaseStatOrderSupplierSummaryInput) (out *model.PurchaseStatOrderSupplierSummaryOutput, err error) {
	query := dao.SupplierOrderItem.Filter(ctx, &in.BaseList, in.Where)
	whereOrderCount, argsOrderCount := dao.SupplierOrderItem.Ctx(ctx).Builder().
		Where(dao.SupplierOrderItem.Columns().OrderType, consts.PurchaseOrder).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := dao.SupplierOrderItem.Ctx(ctx).Builder().
		Where(dao.SupplierOrderItem.Columns().OrderType, consts.PurchaseOrderReturn).
		Build()
	query = query.Fields(
		fmt.Sprintf("COUNT(DISTINCT %s) AS order_count", dao.SupplierOrderItem.Columns().OrderId),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS item_quantity_count", dao.SupplierOrderItem.Columns().Quantity, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS item_quantity_return_count", dao.SupplierOrderItem.Columns().Quantity, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.SupplierOrderItem.Columns().Amount, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.SupplierOrderItem.Columns().Amount, whereOrderReturnCount),
	)
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return &model.PurchaseStatOrderSupplierSummaryOutput{}, nil
	}
	out.TotalItemQuantity, _ = decimal.NewFromFloat(out.ItemQuantityCount).Sub(decimal.NewFromFloat(out.ItemQuantityReturnCount)).Float64()
	out.TotalAmount, _ = decimal.NewFromFloat(out.TotalOrderAmount).Sub(decimal.NewFromFloat(out.TotalOrderReturnAmount)).Float64()
	return
}

func (s *sPurchase) StatOrderSupplierList(ctx context.Context, in *model.PurchaseStatOrderSupplierListInput) (out *model.PurchaseStatOrderSupplierListOutput, err error) {
	out = &model.PurchaseStatOrderSupplierListOutput{Items: make([]*model.PurchaseStatOrderSupplierListItem, 0), Size: in.Size, Page: in.Page}

	query := dao.SupplierOrderItem.Filter(ctx, &in.BaseList, in.Where)
	whereOrderCount, argsOrderCount := query.Builder().
		Where(dao.SupplierOrderItem.Columns().OrderType, consts.PurchaseOrder).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := query.Builder().
		Where(dao.SupplierOrderItem.Columns().OrderType, consts.PurchaseOrderReturn).
		Build()
	query = query.Group(dao.SupplierOrderItem.Columns().ProductId, dao.SupplierOrderItem.Columns().ItemId, dao.StockBillItem.Columns().SupplierId, dao.StockBillItem.Columns().UnitId)
	out.Records, err = query.Count()
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	query = query.Fields(
		dao.SupplierOrderItem.Columns().ProductId,
		dao.SupplierOrderItem.Columns().ItemId,
		dao.StockBillItem.Columns().SupplierId,
		dao.StockBillItem.Columns().UnitId,
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS order_unit_quantity_count", dao.SupplierOrderItem.Columns().Quantity, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS order_return_unit_quantity_count", dao.SupplierOrderItem.Columns().Quantity, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.SupplierOrderItem.Columns().Amount, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.SupplierOrderItem.Columns().Amount, whereOrderReturnCount),
	)

	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Page(in.Page, in.Size).Scan(&out.Items)
	if err != nil {
		return nil, err
	}

	supplierId := gdb.ListItemValuesUnique(out.Items, "SupplierId")
	err = dao.Supplier.Ctx(ctx).
		WhereIn(dao.Supplier.Columns().SupplierId, supplierId).
		Limit(len(supplierId)).
		ScanList(&out.Items, "Supplier", "supplier_id:SupplierId")
	if err != nil {
		return nil, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemId).
		Limit(len(itemId)).
		ScanList(&out.Items, "ProductItem", "item_id:ItemId")
	if err != nil {
		return nil, err
	}
	err = dao.ProductSpuGroup.JoinGroup(ctx, gdb.ListItemValuesUnique(out.Items, "ProductId")).
		ScanList(&out.Items, "ProductGroup", "product_id:ProductId")
	if err != nil {
		return nil, err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Items {
		spec, exists := specMap[item.ProductItem.ItemId]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[item.ProductItem.ItemId]
		if !exists {
			units = make([]*model.ProductItemUnitVo, 0)
		}
		out.Items[i].SkuSpec = spec
		out.Items[i].ItemUnit = service.ProductItemUnit().GetSkuUnitDefault(units)

		out.Items[i].TotalQuantityCount, _ = decimal.NewFromFloat(out.Items[i].OrderUnitQuantityCount).
			Sub(decimal.NewFromFloat(out.Items[i].OrderReturnUnitQuantityCount)).Float64()
		out.Items[i].TotalAmount, _ = decimal.NewFromFloat(out.Items[i].TotalOrderAmount).
			Sub(decimal.NewFromFloat(out.Items[i].TotalOrderReturnAmount)).Float64()
	}
	return
}

func (s *sPurchase) StatStockProductSummary(ctx context.Context, in *model.PurchaseStatStockProductSummaryInput) (out *model.PurchaseStatStockProductSummaryOutput, err error) {
	query := dao.StockBillItem.Filter(ctx, &in.BaseList, in.Where)
	whereOrderCount, argsOrderCount := dao.StockBillItem.Ctx(ctx).Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockInPurchase).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := dao.StockBillItem.Ctx(ctx).Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockOutPoReturn).
		Build()
	query = query.Fields(
		fmt.Sprintf("COUNT(DISTINCT %s) FILTER (WHERE %s) AS order_count", dao.StockBillItem.Columns().StockBillId, whereOrderCount),
		fmt.Sprintf("COUNT(DISTINCT %s) FILTER (WHERE %s) AS order_return_count", dao.StockBillItem.Columns().StockBillId, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderReturnCount),
	)
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return &model.PurchaseStatStockProductSummaryOutput{}, nil
	}
	out.TotalAmount, _ = decimal.NewFromFloat(out.TotalOrderAmount).Sub(decimal.NewFromFloat(out.TotalOrderReturnAmount)).Float64()
	return
}

func (s *sPurchase) StatStockProductList(ctx context.Context, in *model.PurchaseStatStockProductListInput) (out *model.PurchaseStatStockProductListOutput, err error) {
	out = &model.PurchaseStatStockProductListOutput{Items: make([]*model.PurchaseStatProductListItem, 0), Size: in.Size, Page: in.Page}

	query := dao.StockBillItem.Filter(ctx, &in.BaseList, in.Where)
	whereOrderCount, argsOrderCount := query.Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockInPurchase).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := query.Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockOutPoReturn).
		Build()
	query = query.Group(dao.StockBillItem.Columns().ProductId, dao.StockBillItem.Columns().ItemId, dao.StockBillItem.Columns().BaseUnitId)
	out.Records, err = query.Count()
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	query = query.Fields(
		dao.StockBillItem.Columns().ProductId,
		dao.StockBillItem.Columns().ItemId,
		fmt.Sprintf(`%s AS %s`, dao.StockBillItem.Columns().BaseUnitId, "unit_id"),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS order_unit_quantity_count", dao.StockBillItem.Columns().BaseUnitQuantity, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS order_return_unit_quantity_count", dao.StockBillItem.Columns().BaseUnitQuantity, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderReturnCount),
	)

	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Page(in.Page, in.Size).Scan(&out.Items)
	if err != nil {
		return nil, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemId).
		Limit(len(itemId)).
		ScanList(&out.Items, "ProductItem", "item_id:ItemId")
	if err != nil {
		return nil, err
	}

	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	err = dao.ProductSpuGroup.JoinGroup(ctx, gdb.ListItemValuesUnique(out.Items, "ProductId")).
		ScanList(&out.Items, "ProductGroup", "product_id:ProductId")
	if err != nil {
		return nil, err
	}
	for i, item := range out.Items {
		spec, exists := specMap[item.ProductItem.ItemId]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[item.ProductItem.ItemId]
		if !exists {
			units = make([]*model.ProductItemUnitVo, 0)
		}
		out.Items[i].SkuSpec = spec
		out.Items[i].ItemUnit = service.ProductItemUnit().GetSkuUnitDefault(units)

		// 采购退单导出的出库，数量是负数，所以要相加
		out.Items[i].TotalQuantityCount, _ = decimal.NewFromFloat(out.Items[i].OrderUnitQuantityCount).
			Add(decimal.NewFromFloat(out.Items[i].OrderReturnUnitQuantityCount)).Float64()
		out.Items[i].TotalAmount, _ = decimal.NewFromFloat(out.Items[i].TotalOrderAmount).
			Sub(decimal.NewFromFloat(out.Items[i].TotalOrderReturnAmount)).Float64()
	}
	return
}

func (s *sPurchase) StatStockSupplierSummary(ctx context.Context, in *model.PurchaseStatStockSupplierSummaryInput) (out *model.PurchaseStatStockSupplierSummaryOutput, err error) {
	query := dao.StockBillItem.Filter(ctx, &in.BaseList, in.Where)
	if in.Search != "" {
		query = query.WhereLike(dao.StockBillItem.Columns().StockBillId, "%"+in.Search+"%")
	}
	whereOrderCount, argsOrderCount := dao.StockBillItem.Ctx(ctx).Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockInPurchase).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := dao.StockBillItem.Ctx(ctx).Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockOutPoReturn).
		Build()
	query = query.Fields(
		fmt.Sprintf("COUNT(DISTINCT %s) FILTER (WHERE %s) AS order_count", dao.StockBillItem.Columns().StockBillId, whereOrderCount),
		fmt.Sprintf("COUNT(DISTINCT %s) FILTER (WHERE %s) AS order_return_count", dao.StockBillItem.Columns().StockBillId, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderReturnCount),
	)
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return &model.PurchaseStatStockSupplierSummaryOutput{}, nil
	}
	out.TotalAmount, _ = decimal.NewFromFloat(out.TotalOrderAmount).Sub(decimal.NewFromFloat(out.TotalOrderReturnAmount)).Float64()
	return
}

func (s *sPurchase) StatStockSupplierList(ctx context.Context, in *model.PurchaseStatStockSupplierListInput) (out *model.PurchaseStatStockSupplierListOutput, err error) {
	out = &model.PurchaseStatStockSupplierListOutput{Items: make([]*model.PurchaseStatSupplierProductListItem, 0), Size: in.Size, Page: in.Page}

	query := dao.StockBillItem.Filter(ctx, &in.BaseList, in.Where)
	whereOrderCount, argsOrderCount := query.Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockInPurchase).
		Build()
	whereOrderReturnCount, argsOrderReturnCount := query.Builder().
		Where(dao.StockBillItem.Columns().TransportTypeId, consts.StockOutPoReturn).
		Build()
	query = query.Group(dao.StockBillItem.Columns().ProductId, dao.StockBillItem.Columns().ItemId, dao.StockBillItem.Columns().SupplierId, dao.StockBillItem.Columns().BaseUnitId)
	out.Records, err = query.Count()
	if err != nil {
		return nil, err
	}
	if out.Records == 0 {
		return
	}
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))

	query = query.Fields(
		dao.StockBillItem.Columns().ItemId,
		dao.StockBillItem.Columns().ProductId,
		dao.StockBillItem.Columns().SupplierId,
		fmt.Sprintf(`%s AS %s`, dao.StockBillItem.Columns().BaseUnitId, "unit_id"),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS order_unit_quantity_count", dao.StockBillItem.Columns().BaseUnitQuantity, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS order_return_unit_quantity_count", dao.StockBillItem.Columns().BaseUnitQuantity, whereOrderReturnCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderCount),
		fmt.Sprintf("SUM(%s) FILTER (WHERE %s) AS total_order_return_amount", dao.StockBillItem.Columns().BillItemSubtotal, whereOrderReturnCount),
	)

	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	for _, arg := range append(argsOrderCount, argsOrderReturnCount...) {
		query = query.Args(arg)
	}
	err = query.Page(in.Page, in.Size).Scan(&out.Items)
	if err != nil {
		return nil, err
	}

	supplierId := gdb.ListItemValuesUnique(out.Items, "SupplierId")
	err = dao.Supplier.Ctx(ctx).
		WhereIn(dao.Supplier.Columns().SupplierId, supplierId).
		Limit(len(supplierId)).
		ScanList(&out.Items, "Supplier", "supplier_id:SupplierId")
	if err != nil {
		return nil, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ItemId, itemId).
		Limit(len(itemId)).
		ScanList(&out.Items, "ProductItem", "item_id:ItemId")
	if err != nil {
		return nil, err
	}
	err = dao.ProductSpuGroup.JoinGroup(ctx, gdb.ListItemValuesUnique(out.Items, "ProductId")).
		ScanList(&out.Items, "ProductGroup", "product_id:ProductId")
	if err != nil {
		return nil, err
	}
	specMap, err := service.ProductSpec().GetSkuSpecMap(ctx, gvar.New(itemId).Uint64s())
	if err != nil {
		return nil, err
	}
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, gvar.New(itemId).Uint64s())
	if errProductUnit != nil {
		return nil, errProductUnit
	}
	for i, item := range out.Items {
		spec, exists := specMap[item.ProductItem.ItemId]
		if !exists {
			spec = make([]*model.ISpecVo, 0)
		}
		units, exists := productUnits[item.ProductItem.ItemId]
		if !exists {
			units = make([]*model.ProductItemUnitVo, 0)
		}
		out.Items[i].SkuSpec = spec
		out.Items[i].ItemUnit = service.ProductItemUnit().GetSkuUnitDefault(units)

		// 采购退单导出的出库，数量是负数，所以要相加
		out.Items[i].TotalQuantityCount, _ = decimal.NewFromFloat(out.Items[i].OrderUnitQuantityCount).
			Add(decimal.NewFromFloat(out.Items[i].OrderReturnUnitQuantityCount)).Float64()
		out.Items[i].TotalAmount, _ = decimal.NewFromFloat(out.Items[i].TotalOrderAmount).
			Sub(decimal.NewFromFloat(out.Items[i].TotalOrderReturnAmount)).Float64()
	}
	return
}
