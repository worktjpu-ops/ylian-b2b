package store

import (
	"context"
	"yinglianai.com/internal/consts"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sStoreCart struct{}

func init() {
	service.RegisterStoreCart(NewStoreCart())
}

func NewStoreCart() *sStoreCart {
	return &sStoreCart{}
}

// Add 新增采购清单
func (s *sStoreCart) Add(ctx context.Context, in *model.StoreCartSaveInput) (err error) {
	if len(in.CartItems) == 0 {
		return gerror.NewCode(code.CartAddFail, "数据不能为空")
	}
	itemIds := make([]interface{}, 0, len(in.CartItems))
	for i := range in.CartItems {
		itemIds = append(itemIds, in.CartItems[i].ItemId)
	}
	productItems, errGet := dao.ProductItem.Find(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{ItemId: itemIds},
	})
	if errGet != nil {
		return errGet
	}
	for i := range in.CartItems {
		isExists := false
		for j := range productItems {
			if productItems[j].ItemId != gvar.New(in.CartItems[i].ItemId).Uint64() {
				continue
			}
			isExists = true
			if productItems[j].ProductId != gvar.New(in.CartItems[i].ProductId).Uint64() {
				return gerror.NewCode(code.CartAddFail, "店铺数据错误")
			}
			break
		}

		if !isExists {
			return gerror.NewCode(code.CartAddFail, "SKU不存在")
		}
	}

	err = dao.StoreCartItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		_, errSave := dao.StoreCartItem.Saves(ctx, in.CartItems)

		if errSave != nil {
			return errSave
		}

		return nil
	})

	return
}

// Edit 新增采购清单
func (s *sStoreCart) Edit(ctx context.Context, in *model.StoreCartSaveInput) (err error) {
	storeIds := make([]interface{}, 0, len(in.CartItems))
	storeIdMp := make(map[interface{}]struct{}, len(in.CartItems))
	for i := range in.CartItems {
		if _, ok := storeIdMp[in.CartItems[i].StoreId]; !ok {
			storeIdMp[in.CartItems[i].StoreId] = struct{}{}
			storeIds = append(storeIds, in.CartItems[i].StoreId)
		}
	}

	oldCartItems, errGets := dao.StoreCartItem.Gets(ctx, storeIds)
	if errGets != nil {
		return errGets
	}
	newMp := make(map[interface{}]struct{}, len(oldCartItems))
	oldMp := make(map[interface{}]*entity.StoreCartItem, len(oldCartItems))
	deleteItemIds := make([]interface{}, 0, len(oldCartItems))
	for _, item := range in.CartItems {
		newMp[item.ItemId] = struct{}{}
	}

	for i := range oldCartItems {
		if _, ok := newMp[oldCartItems[i].ItemId]; !ok {
			deleteItemIds = append(deleteItemIds, oldCartItems[i].ItemId)
		}
		oldMp[oldCartItems[i].ItemId] = oldCartItems[i]
	}
	for i := range in.CartItems {
		if _, ok := oldMp[in.CartItems[i].ItemId]; !ok {
			return gerror.New("商品不存在")
		}
	}

	err = dao.StoreCartItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除旧采购清单
		if len(deleteItemIds) > 0 {
			_, errRemove := dao.StoreCartItem.Remove(ctx, storeIds, deleteItemIds)
			if errRemove != nil {
				return errRemove

			}
		}
		// 新增采购清单
		if len(in.CartItems) > 0 {
			_, errSave := dao.StoreCartItem.Saves(ctx, in.CartItems)

			if errSave != nil {
				return errSave
			}
		}
		return nil
	})
	return
}

// Remove 删除采购清单
func (s *sStoreCart) Remove(ctx context.Context, storeId, itemIds any) (err error) {
	err = dao.StoreCartItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, errRemove := dao.StoreCartItem.Remove(ctx, storeId, itemIds)

		if errRemove != nil {
			return errRemove
		}
		return nil
	})

	return err
}

// Stat 采购清单统计
func (s *sStoreCart) Stat(ctx context.Context, in *model.StoreCartPredictionInput) (out *model.StoreCartStatOutput, err error) {

	query := &model.StoreCartListInput{
		BaseList: ml.BaseList{
			WhereExt: make([]*ml.WhereExt, 0),
		},
	}

	if !g.IsEmpty(in.StoreId) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.StoreCartItem.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.StartTime) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.StoreCartItem.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: dao.StoreCartItem.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}
	num, err := dao.StoreCartItem.Count(ctx, query)
	if err != nil {
		return nil, err
	}
	out = &model.StoreCartStatOutput{}
	out.SkuNum = num
	return out, nil
}

// Prediction 采购清单预测列表
func (s *sStoreCart) Prediction(ctx context.Context, in *model.StoreCartPredictionInput) (out *model.StoreCartPredictionOutput, err error) {
	return NewPredictionLogic(in).Do(ctx)
}

// List 采购清单列表
func (s *sStoreCart) List(ctx context.Context, in *model.StoreCartListInput) (out *model.StoreCartOutput, err error) {
	// 采购清单列表
	cartItems, errDao := s.Find(ctx, in)
	if errDao != nil {
		return nil, errDao
	}
	out = &model.StoreCartOutput{
		CartItems: make([]*model.StoreCartItemVo, 0),
	}
	if len(cartItems) == 0 {
		return out, nil
	}

	// 获取商品信息
	itemIds := make([]int64, 0, len(cartItems))
	for _, item := range cartItems {
		itemIds = append(itemIds, item.ItemId)
	}
	err = dao.ProductItemUnit.Ctx(ctx).
		WhereIn(dao.ProductItemUnit.Columns().ItemId, itemIds).
		ScanList(&cartItems, "Unit", "UnitId")

	productItem, errSrv := service.ProductItem().Gets(ctx, array.ArrayUnique(itemIds))

	cartMap := make(map[uint64]*entity.StoreCartItem)
	storeIds := make([]uint, 0, len(productItem))
	for _, item := range cartItems {
		cartMap[uint64(item.ItemId)] = item
		storeIds = append(storeIds, uint(item.StoreId))
	}

	for _, item := range productItem {
		item.UnitId = cartMap[item.ItemId].UnitId
		if cartMap[item.ItemId].Unit != nil {
			item.ItemUnitPrice = cartMap[item.ItemId].Unit.UnitPrice
			item.ItemMarketPrice = cartMap[item.ItemId].Unit.UnitPrice
			item.ItemCostPrice = cartMap[item.ItemId].Unit.UnitPrice
			item.ItemSalePrice = cartMap[item.ItemId].Unit.UnitPrice
		}
	}
	//根据协议价进行处理
	errProtocol := service.StoreProtocolPrice().DealSkusForBuyer(ctx, productItem)
	if errProtocol != nil {
		return nil, errProtocol
	}

	if errSrv != nil {
		return nil, errSrv
	}

	groupIds := make([]uint, 0, len(productItem))
	productItemMap := make(map[int64]*entity.ProductItem, len(productItem))
	for _, item := range productItem {
		productItemMap[int64(item.ItemId)] = item
		groupIds = append(groupIds, item.GroupId)
		storeIds = append(storeIds, item.StoreId)
	}

	groups, errCategory := service.ProductGroup().Gets(ctx, groupIds)
	if errCategory != nil {
		return nil, errCategory
	}
	groupMap := make(map[uint]*entity.ProductGroup, len(groups))
	for _, item := range groups {
		groupMap[uint(item.GroupId)] = item
	}

	storeBaseMp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return nil, errStoreBase
	}

	out.CartItems = make([]*model.StoreCartItemVo, len(cartItems))
	for i, cartItem := range cartItems {
		out.CartItems[i] = &model.StoreCartItemVo{
			StoreCartItem: *cartItem,
		}
		if v, ok := productItemMap[cartItem.ItemId]; ok {
			out.CartItems[i].ItemName = v.ItemName
			out.CartItems[i].AvailableQuantity = v.AvailableQuantity
			out.CartItems[i].ItemSalePrice = v.ItemSalePrice
			out.CartItems[i].ItemMinSaleQuantity = v.ItemMinSaleQuantity
			out.CartItems[i].CategoryId = v.GroupId
			out.CartItems[i].ItemEnable = v.ItemEnable
			out.CartItems[i].ProductStoreId = v.StoreId
		}
		if v, ok := groupMap[out.CartItems[i].CategoryId]; ok {
			out.CartItems[i].CategoryName = v.GroupName
		}
		if v, ok := storeBaseMp[out.CartItems[i].ProductStoreId]; ok {
			out.CartItems[i].ProductStore = v
		}
		if v, ok := storeBaseMp[uint(out.CartItems[i].StoreId)]; ok {
			out.CartItems[i].StoreName = v.StoreName
			out.CartItems[i].StoreLogo = v.StoreLogo
			out.CartItems[i].StoreGradeId = v.StoreGradeId
		}
	}

	if err := s.injectSpecVo(ctx, out); err != nil {
		return nil, err
	}
	return out, err
}

func (s *sStoreCart) injectSpecVo(ctx context.Context, in *model.StoreCartOutput) error {
	if len(in.CartItems) == 0 {
		return nil
	}
	itemIds := make([]uint64, 0, len(in.CartItems))
	for i := range in.CartItems {
		itemIds = append(itemIds, uint64(in.CartItems[i].ItemId))
	}
	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errSpecVoMap != nil {
		return errSpecVoMap
	}
	for i := range in.CartItems {
		if v, ok := specVoMap[uint64(in.CartItems[i].ItemId)]; ok {
			in.CartItems[i].SkuSpec = v
		}
	}
	return nil
}

// Find 查询数据
func (s *sStoreCart) Find(ctx context.Context, in *model.StoreCartListInput) (out []*entity.StoreCartItem, err error) {
	query := dao.StoreCartItem.Ctx(ctx).As("ci").
		InnerJoin(dao.ProductItemUnit.Table(), "iu", "ci.item_id = iu.item_id and ci.unit_id = iu.unit_id").
		InnerJoin(dao.ProductItem.Table(), "pi", "ci.item_id = pi.item_id").
		Where("ci."+dao.StoreCartItem.Columns().StoreId, service.BizCtx().GetStoreId(ctx)).
		Where("iu."+dao.ProductItemUnit.Columns().IsSale, true).
		Where("pi."+dao.ProductItem.Columns().ItemEnable, consts.ProductStateNormal).
		OrderAsc("ci."+dao.StoreCartItem.Columns().ProductId).
		OrderAsc("ci."+dao.StoreCartItem.Columns().ItemId).
		OmitNil().Fields("ci.*").
		Page(in.Page, in.Size)
	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	if len(out) == 0 {
		return out, err
	}

	// 过滤掉对其不可见的商品SKU
	productIds := array.ColumnAny[*entity.StoreCartItem, int64](out, "ProductId")
	filterMp, errScope := service.ProductItem().DealReleaseScopeForBuyer(ctx, productIds, service.BizCtx().GetStoreId(ctx))
	if errScope != nil {
		return nil, errScope
	}
	tmp := make([]*entity.StoreCartItem, 0)
	for _, item := range out {
		if visible, ok := filterMp[item.ProductId]; ok && visible {
			tmp = append(tmp, item)
		}
	}
	out = tmp

	return
}

type (
	PredictionLogic struct {
		in *model.StoreCartPredictionInput
	}
)

func NewPredictionLogic(in *model.StoreCartPredictionInput) *PredictionLogic {
	return &PredictionLogic{in: in}
}

func (t *PredictionLogic) Do(ctx context.Context) (out *model.StoreCartPredictionOutput, err error) {

	out = &model.StoreCartPredictionOutput{
		CartItems: make([]*model.StoreCartPredictionItemVo, 0),
	}
	items, errList := t.getList(ctx)
	if errList != nil {
		return nil, errList
	}
	if len(items) == 0 {
		return out, nil
	}

	// 过滤掉对其不可见的商品SKU
	productIds := array.ColumnAny[*model.StoreCartPredictionItemVo, int64](items, "ProductId")
	filterMp, errScope := service.ProductItem().DealReleaseScopeForBuyer(ctx, productIds, service.BizCtx().GetStoreId(ctx))
	if errScope != nil {
		return nil, errScope
	}
	for _, v := range items {
		if visible, ok := filterMp[v.ProductId]; ok && visible {
			out.CartItems = append(out.CartItems, v)
		}
	}

	if errInject := t.injectStore(ctx, out); errInject != nil {
		return nil, errInject
	}

	out.LastOrderUserId = service.BizCtx().GetUserId(ctx)
	out.LastOrderUserNickname = service.BizCtx().GetUser(ctx).UserNickname
	out.LastOrderCreatedAt = gtime.Now()

	return out, err
}
func (t *PredictionLogic) getList(ctx context.Context) ([]*model.StoreCartPredictionItemVo, error) {
	out := make([]*model.StoreCartPredictionItemVo, 0)

	m := dao.OrderItem.Ctx(ctx).As("oi").
		InnerJoin(dao.ProductItem.Table(), "pi", "oi.item_id = pi.item_id").
		Where("pi."+dao.ProductItem.Columns().ItemEnable, consts.ProductStateNormal).
		Group("oi.item_id, oi.unit_id, oi.product_id, oi.store_id").
		Fields("oi.item_id,oi.unit_id,oi.product_id,oi.store_id,sum(oi.order_item_quantity) prediction_num, (array_agg(oi.item_name))[1] as item_name")

	if !g.IsEmpty(t.in.StoreId) {
		m = m.Where("oi."+dao.OrderItem.Columns().BuyerStoreId, t.in.StoreId)
	}
	if !g.IsEmpty(t.in.StartTime) {
		m = m.WhereGTE("oi."+dao.OrderItem.Columns().CreatedAt, t.in.StartTime)
	}
	if !g.IsEmpty(t.in.EndTime) {
		m = m.WhereLT("oi."+dao.OrderItem.Columns().CreatedAt, t.in.EndTime)
	}

	if t.in.Tag == "last" {
		m = dao.OrderItem.Ctx(ctx).As("oi").
			InnerJoin(dao.StoreCartItem.Table(), "ci", "ci.item_id = oi.item_id and ci.unit_id = oi.unit_id").
			InnerJoin(dao.ProductItem.Table(), "pi", "ci.item_id = pi.item_id").
			InnerJoin(dao.ProductItemUnit.Table(), "iu", "ci.item_id = iu.item_id and ci.unit_id = iu.unit_id").
			Where("iu."+dao.ProductItemUnit.Columns().IsSale, true).
			Where("pi."+dao.ProductItem.Columns().ItemEnable, consts.ProductStateNormal).
			Group("oi.item_id,oi.unit_id,oi.product_id,oi.store_id,date_trunc( 'day', oi.created_at)").
			Fields(`oi.item_id,oi.unit_id,oi.product_id,oi.store_id,sum(oi.order_item_quantity) prediction_num, (array_agg(oi.item_name))[1] item_name,date_trunc( 'day',oi.created_at) created_at`).
			Order("oi.item_id ASC,oi.unit_id ASC,created_at desc")

		if !g.IsEmpty(t.in.StoreId) {
			m = m.Where("oi."+dao.OrderItem.Columns().BuyerStoreId, t.in.StoreId).
				Where("ci."+dao.StoreCartItem.Columns().StoreId, t.in.StoreId)
		}
		m = g.Model("? as A", m).
			Group("item_id, unit_id, product_id, store_id").
			Fields(`item_id, unit_id, product_id, store_id, (array_agg(prediction_num))[1] prediction_num, (array_agg(item_name))[1] item_name`)
	}
	errStat := m.Scan(&out)
	if errStat != nil {
		return nil, errStat
	}
	return out, nil
}

func (t *PredictionLogic) injectStore(ctx context.Context, out *model.StoreCartPredictionOutput) error {
	if len(out.CartItems) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(out.CartItems))
	for i := range out.CartItems {
		storeIds = append(storeIds, out.CartItems[i].StoreId)
	}

	// 获取店铺信息
	storeBases, errStoreBase := service.StoreBase().Find(ctx, &model.StoreBaseListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.StoreBase.Columns().StoreId, Val: storeIds, Symbol: ml.IN},
			},
		},
	})
	if errStoreBase != nil {
		return errStoreBase
	}
	storeBaseMp := make(map[uint]*entity.StoreBase, len(storeBases))
	for i := range storeBases {
		storeBaseMp[storeBases[i].StoreId] = storeBases[i]
	}
	// 注入店铺信息
	for i := range out.CartItems {
		if _, ok := storeBaseMp[out.CartItems[i].StoreId]; ok {
			out.CartItems[i].StoreName = storeBaseMp[out.CartItems[i].StoreId].StoreName
			out.CartItems[i].StoreLogo = storeBaseMp[out.CartItems[i].StoreId].StoreLogo
		}
	}
	return nil
}
