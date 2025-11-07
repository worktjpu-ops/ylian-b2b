package stock

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"math"
	"yinglianai.com/internal/model/entity"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sStock struct{}

func init() {
	service.RegisterStock(NewStock())
}

func NewStock() *sStock {
	return &sStock{}
}

func (s *sStock) List(ctx context.Context, in *model.StockListInput) (out *model.StockListOutput, err error) {
	m := dao.WarehouseItem.Filter(ctx, &in.BaseList, in.Where)
	out = &model.StockListOutput{Page: in.Page, Size: in.Size, Items: make([]*model.StockListVo, 0)}

	if in.Search != "" {
		sub := dao.ProductItem.Ctx(ctx).Fields(dao.ProductItem.Columns().ItemId).
			WhereLike(dao.ProductItem.Columns().ItemName, "%"+in.Search+"%").
			WhereOrLike(dao.ProductItem.Columns().ItemNumber, "%"+in.Search+"%")
		m = m.WhereIn(dao.WarehouseItem.Columns().ItemId, sub)
	}
	err = m.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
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
	return out, nil
}

// EditAlertQuantity 编辑库存预警数量
func (s *sStock) EditAlertQuantity(ctx context.Context, in *model.StockAlarmEditQuantityInput) (out *model.StockAlarmEditQuantityOutput, err error) {
	out = &model.StockAlarmEditQuantityOutput{}

	_, errEdit := dao.ProductItem.EditWhere(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId:  in.ItemId,
			StoreId: in.StoreId,
		},
	}, &do.ProductItem{
		ItemMinQuantity: in.ItemMinQuantity,
		ItemMaxQuantity: in.ItemMaxQuantity,
	})
	if errEdit != nil {
		return out, errEdit
	}

	return out, nil
}

func (s *sStock) AlarmList(ctx context.Context, in *model.StockAlarmListInput) (out *model.StockAlarmListOutput, err error) {
	out = &model.StockAlarmListOutput{Page: in.Page, Size: in.Size, Items: make([]*model.StockAlarmListVo, 0)}
	m := dao.ProductItem.Ctx(ctx).As("pi").
		LeftJoin(dao.WarehouseItem.Table(), "wi", "pi.item_id = wi.item_id").
		Where("pi."+dao.ProductItem.Columns().StoreId, in.StoreId).
		Where(
			g.Model().Builder().
				WhereOrGT("pi."+dao.ProductItem.Columns().ItemMinQuantity, 0).
				WhereOrGT("pi."+dao.ProductItem.Columns().ItemMaxQuantity, 0),
		).
		Fields("pi.*,COALESCE(sum(wi.quantity-wi.lock_quantity)) quantity,COALESCE(SUM(wi.quantity),0) available_quantity").
		Group("pi.item_id").OrderDesc("pi.item_id")

	if in.Search != "" {
		m = m.Where(
			g.Model().Builder().
				WhereOrLike("pi."+dao.ProductItem.Columns().ItemName, "%"+in.Search+"%").
				WhereOrLike("pi."+dao.ProductItem.Columns().ItemNumber, "%"+in.Search+"%"),
		)
	}
	if in.ProductId != 0 {
		m = m.Where("pi."+dao.ProductItem.Columns().ProductId, in.ProductId)
	}
	if len(in.GroupId) > 0 {
		m = m.InnerJoin(dao.ProductSpuGroup.Table(), "sg1", "sg1.product_id = pi.product_id").
			WhereIn("sg1."+dao.ProductSpuGroup.Columns().GroupId, in.GroupId)
	}
	if in.AlarmType == "min_quantity" {
		m = m.Having("pi.item_min_quantity > 0 AND COALESCE(SUM(wi.quantity),0) <= pi.item_min_quantity")
	} else if in.AlarmType == "max_quantity" {
		m = m.Having("pi.item_max_quantity > 0 AND COALESCE(SUM(wi.quantity),0) >= pi.item_max_quantity")
	} else {
		//m = m.Having("( pi.item_min_quantity > 0 AND SUM ( wi.quantity ) <= pi.item_min_quantity ) OR ( pi.item_max_quantity > 0 AND SUM ( wi.quantity ) >= pi.item_max_quantity )")
	}

	err = m.Page(in.Page, in.Size).ScanAndCount(&out.Items, &out.Records, false)
	out.Total = int(math.Ceil(float64(out.Records) / float64(out.Size)))
	if err != nil || out.Records == 0 {
		return out, err
	}

	itemId := gdb.ListItemValuesUnique(out.Items, "ItemId")
	err = dao.WarehouseItem.Ctx(ctx).
		WhereIn(dao.WarehouseItem.Columns().ItemId, itemId).
		ScanList(&out.Items, "WarehouseItem", "ItemId:ItemId")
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

	wIds := make([]int, 0)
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
		for _, v := range item.WarehouseItem {
			wIds = append(wIds, v.WarehouseId)
		}
	}

	wh := make([]*entity.WarehouseBase, 0)
	err = dao.WarehouseBase.Ctx(ctx).Fields(dao.WarehouseBase.Columns().Id, dao.WarehouseBase.Columns().Name).
		WhereIn(dao.WarehouseBase.Columns().Id, wIds).
		Scan(&wh)
	if err != nil {
		return nil, err
	}
	for i, item := range out.Items {
		for j, v := range item.WarehouseItem {
			for _, w := range wh {
				if int64(v.WarehouseId) == w.Id {
					out.Items[i].WarehouseItem[j].Name = w.Name
					break
				}
			}
		}
	}

	return out, nil
}
