package trade

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sOrderItem struct{}

func init() {
	service.RegisterOrderItem(NewOrderItem())
}

func NewOrderItem() *sOrderItem {
	return &sOrderItem{}
}

// Get 读取订单
func (s *sOrderItem) Get(ctx context.Context, id any) (out *entity.OrderItem, err error) {
	var list []*entity.OrderItem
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
func (s *sOrderItem) Gets(ctx context.Context, id any) (list []*entity.OrderItem, err error) {
	err = dao.OrderItem.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sOrderItem) Find(ctx context.Context, in *do.OrderItemListInput) (out []*entity.OrderItem, err error) {
	out, err = dao.OrderItem.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sOrderItem) List(ctx context.Context, in *do.OrderItemListInput) (out *do.OrderItemListOutput, err error) {
	out, err = dao.OrderItem.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sOrderItem) Add(ctx context.Context, in *do.OrderItem) (lastInsertId int64, err error) {
	lastInsertId, err = dao.OrderItem.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sOrderItem) Edit(ctx context.Context, in *do.OrderItem) (affected int64, err error) {
	_, err = dao.OrderItem.Edit(ctx, in.OrderId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sOrderItem) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.OrderItem.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// Save 保存
func (s *sOrderItem) Save(ctx context.Context, in *do.OrderItem) (affected int64, err error) {
	return dao.OrderItem.Save(ctx, in)
}

// Saves 保存
func (s *sOrderItem) Saves(ctx context.Context, in []*do.OrderItem) (affected int64, err error) {
	return dao.OrderItem.Saves(ctx, in)
}

// FindForBuyerVo 保存
func (s *sOrderItem) FindForBuyerVo(ctx context.Context, in *do.OrderItemListInput) (out []*model.BuyerOrderItemVo, err error) {
	orderItems, errOrderItem := s.Find(ctx, in)
	if errOrderItem != nil {
		return nil, errOrderItem
	}
	out = make([]*model.BuyerOrderItemVo, 0, len(orderItems))

	orderIds := make([]string, 0, len(orderItems))
	orderItemIds := make([]uint64, 0, len(orderItems))
	for _, item := range orderItems {
		orderIds = append(orderIds, item.OrderId)
		orderItemIds = append(orderItemIds, item.OrderItemId)
	}

	receivedItems, errReceive := dao.OrderItemReceive.Find(ctx, &do.OrderItemReceiveListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.OrderItemReceive.Columns().OrderId, Val: orderIds, Symbol: ml.IN},
			},
		},
	})
	if errReceive != nil {
		return nil, errReceive
	}

	productComment, errProductComment := dao.ProductComment.Find(ctx, &model.ProductCommentListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.ProductComment.Columns().OrderId, Val: orderIds, Symbol: ml.IN},
			},
		},
	})
	if errProductComment != nil {
		return nil, errProductComment
	}

	orderItemInfoMp, errOrderItemInfo := service.OrderItemInfo().GetOrderItemInfoVo(ctx, orderItemIds)
	if errOrderItemInfo != nil {
		return nil, errOrderItemInfo
	}

	for _, item := range orderItems {
		vo := &model.BuyerOrderItemVo{}
		if errScan := gconv.Scan(item, &vo); errScan != nil {
			return nil, errScan
		}
		if len(receivedItems) > 0 {
			for m := range receivedItems {
				if receivedItems[m].ItemId == int64(vo.ItemId) && receivedItems[m].OrderId == vo.OrderId {
					vo.IsReceive = true
				}
			}
		}
		if len(productComment) > 0 {
			for m := range productComment {
				if productComment[m].ItemId == vo.ItemId && productComment[m].OrderId == vo.OrderId {
					vo.IsComment = true
				}
			}
		}
		if _, ok := orderItemInfoMp[vo.OrderItemId]; ok {
			vo.ItemInfo = orderItemInfoMp[vo.OrderItemId]
		}
		out = append(out, vo)
	}

	errLogistics := dao.OrderLogisticsItem.Ctx(ctx).
		WhereIn(dao.OrderLogisticsItem.Columns().OrderItemId, orderItemIds).
		Limit(len(orderItemIds)).
		ScanList(&out, "ItemLogistics", "OrderItemId")
	if errLogistics != nil {
		return nil, errLogistics
	}

	return out, err
}

func (s *sOrderItem) buildOrderItemQuery(ctx context.Context, in *model.SellerOrderItemInput) *do.OrderItemListInput {
	req := &do.OrderItemListInput{}

	if in.StoreId > 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oii." + dao.OrderItem.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(in.OrderId) != 0 {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oii." + dao.OrderItem.Columns().OrderId,
			Val:    in.OrderId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.OrderItemId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "oii." + dao.OrderItem.Columns().OrderItemId,
			Val:    in.OrderItemId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(in.WarehouseId) {
		req.WhereExt = append(req.WhereExt, &ml.WhereExt{
			Column: "wi." + dao.WarehouseItem.Columns().WarehouseId,
			Val:    in.WarehouseId,
			Symbol: ml.IN,
		})
	}

	return req
}

// List 分页读取
func (s *sOrderItem) findOrderItem(ctx context.Context, p *model.SellerOrderItemInput) (out []*model.SellerOrderItemVo, err error) {
	in := s.buildOrderItemQuery(ctx, p)

	query := dao.OrderItem.Ctx(ctx).As("oii")

	if !g.IsEmpty(p.WarehouseId) {
		query = query.InnerJoin(dao.WarehouseItem.Table(), "wi", "oii.item_id = wi.item_id").Group("oii.order_item_id")
	}
	if !g.IsEmpty(p.IsShowItemNumber) {
		query = query.InnerJoin(dao.ProductItem.Table(), "pi", "oii.item_id = pi.item_id")
	}
	query = query.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = make([]*model.SellerOrderItemVo, 0, 10)
	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}
	// 分页
	if !g.IsEmpty(p.IsShowItemNumber) {
		query = query.Fields("oii.*, pi.item_number")
	} else {
		query = query.Fields("oii.*")
	}

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// FindForSellerVo 保存
func (s *sOrderItem) FindForSellerVo(ctx context.Context, in *model.SellerOrderItemInput) ([]*model.SellerOrderItemVo, error) {
	out, errOrderItem := s.findOrderItem(ctx, in)
	if errOrderItem != nil {
		return nil, errOrderItem
	}

	orderIds := make([]string, 0, len(out))
	orderItemIds := make([]uint64, 0, len(out))
	for _, item := range out {
		orderIds = append(orderIds, item.OrderId)
		orderItemIds = append(orderItemIds, item.OrderItemId)
	}

	orderItemInfoMp, errOrderItemInfo := service.OrderItemInfo().GetOrderItemInfoVo(ctx, orderItemIds)
	if errOrderItemInfo != nil {
		return nil, errOrderItemInfo
	}

	for _, item := range out {
		if _, ok := orderItemInfoMp[item.OrderItemId]; ok {
			item.ItemInfo = orderItemInfoMp[item.OrderItemId]
		}
	}
	return out, nil
}

// GetSkuUnitRate 获取商品单位转化关系
func (s *sOrderItem) GetSkuUnitRate(ctx context.Context, orderItemId uint64, unitId int64) (float64, error) {
	_, unit, err := s.GetSkuUnit(ctx, orderItemId, unitId)
	if err != nil {
		return 1, err
	}
	return unit.UnitRate, nil
}

// GetSkuUnit 获取商品单位转化关系
func (s *sOrderItem) GetSkuUnit(ctx context.Context, orderItemId uint64, unitId int64) (*entity.ProductItemUnit, *entity.ProductItemUnit, error) {
	if orderItemId == 0 || unitId == 0 {
		return nil, nil, gerror.New("orderItemId | unitId 参数错误")
	}
	info, err := dao.OrderItemInfo.Get(ctx, orderItemId)
	if err != nil {
		return nil, nil, err
	}
	if info == nil {
		return nil, nil, gerror.New("无数据")
	}
	itemUnit := make([]*entity.ProductItemUnit, 0)
	if err = gconv.Scan(info.ItemUnit, &itemUnit); err != nil {
		return nil, nil, err
	}

	var baseUnit *entity.ProductItemUnit
	var unit *entity.ProductItemUnit
	for _, item := range itemUnit {
		if item.UnitId == unitId {
			unit = item
		}
		if item.IsBase {
			baseUnit = item
		}
	}
	if unit == nil || baseUnit == nil {
		return nil, nil, gerror.NewCode(code.ProductUnitNoExists)
	}

	return baseUnit, unit, nil
}

// MakeItemInfo 获取Item与info的对应关系
func (s *sOrderItem) MakeItemInfo(ctx context.Context, orderId string) ([]*entity.OrderItemInfo, error) {
	list, err := s.Find(ctx, &do.OrderItemListInput{
		Where: do.OrderItem{
			OrderId: orderId,
		},
	})
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}

	listPlus := make([]*entity.OrderItemPlus, 0, len(list))
	itemIdList := make([]uint64, 0, len(list))
	for _, item := range list {
		listPlus = append(listPlus, &entity.OrderItemPlus{
			OrderItem: *item,
		})
		itemIdList = append(itemIdList, item.ItemId)
	}

	itemIds := gdb.ListItemValuesUnique(list, "ItemId")

	errItemUnitDao := dao.ProductItemUnit.Ctx(ctx).
		WhereIn(dao.ProductItemUnit.Columns().ItemId, itemIds).
		ScanList(&listPlus, "Unit", "UnitId")
	if errItemUnitDao != nil {
		return nil, errItemUnitDao
	}

	unitVoMap, errUnitVoMap := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIdList)
	if errUnitVoMap != nil {
		return nil, errUnitVoMap
	}

	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIdList)
	if errSpecVoMap != nil {
		return nil, errSpecVoMap
	}

	itemPlusMap := make(map[uint64]*entity.OrderItemPlus)
	for _, item := range listPlus {
		itemPlusMap[item.OrderItemId] = &entity.OrderItemPlus{
			OrderItem: item.OrderItem,
			Unit:      item.Unit,
			SkuSpec:   gconv.String(specVoMap[item.ItemId]),
			ItemUnit:  gconv.String(unitVoMap[item.ItemId]),
		}
	}

	out := make([]*entity.OrderItemInfo, 0, len(list))

	for _, item := range listPlus {
		itemInfoRow := &entity.OrderItemInfo{}
		itemInfoRow.OrderItemId = item.OrderItemId
		itemInfoRow.ItemUnit = itemPlusMap[item.OrderItemId].ItemUnit
		if itemPlusMap[item.OrderItemId].SkuSpec == "" {
			// 无规格情况下，返回空的json结构字符串[]
			itemInfoRow.SkuSpec = "[]"
		} else {
			itemInfoRow.SkuSpec = itemPlusMap[item.OrderItemId].SkuSpec
		}
		if itemPlusMap[item.OrderItemId].Unit != nil {
			itemInfoRow.UnitName = itemPlusMap[item.OrderItemId].Unit.UnitName
		}
		out = append(out, itemInfoRow)
	}
	return out, nil
}
