package product

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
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

type (
	SellerSkuListLogic struct {
		in *model.SellerSkuListInput
	}
)

const (
	NoImageFlag = "NoImage"
	NoDescFlag  = "NoDesc"
	NoStock     = "NoStock"
	Stock       = "Stock"
)

func NewSellerSkuListLogic(in *model.SellerSkuListInput) *SellerSkuListLogic {
	return &SellerSkuListLogic{in: in}
}

func (t *SellerSkuListLogic) Do(ctx context.Context) (*model.SellerSkuListOutput, error) {
	productItems, errProductItem := t.getList(ctx)
	if errProductItem != nil {
		return nil, errProductItem
	}
	out := &model.SellerSkuListOutput{}
	if errScan := gconv.Scan(productItems, &out); errScan != nil {
		return nil, errScan
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	itemIds := make([]uint64, 0, len(productItems.Items))
	pIds := make([]uint64, 0, len(productItems.Items))
	categoryIds := make([]uint, 0, len(productItems.Items))
	for _, item := range productItems.Items {
		itemIds = append(itemIds, item.ItemId)
		pIds = append(pIds, item.ProductId)
		categoryIds = append(categoryIds, item.CategoryId)
	}

	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if errProductUnit != nil {
		return nil, errProductUnit
	}

	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errSpecVoMap != nil {
		return nil, errSpecVoMap
	}
	categoryMap, errCategoryMap := service.ProductCategory().GetCategoryMp(ctx, categoryIds)
	if errCategoryMap != nil {
		return nil, errCategoryMap
	}
	groupMp, errGroup := service.ProductGroup().GetGroupMp(ctx, pIds)
	if errGroup != nil {
		return nil, errGroup
	}

	query := &do.OrderItemListInput{
		Where: do.OrderItem{ItemId: itemIds},
	}
	stat, errStat := t.StatOrderSkuNum(ctx, query)
	if errStat != nil {
		return nil, errStat
	}

	for _, item := range out.Items {
		item.SkuSpec = make([]*model.ISpecVo, 0)
		item.ItemUnit = make([]*model.ProductItemUnitVo, 0)
		for _, statItem := range stat {
			if item.ItemId == uint64(statItem.ItemId) {
				item.SaleNum = statItem.OrderItemQuantity
				break
			}
		}
		if unit, ok := productUnits[item.ItemId]; ok {
			item.ItemUnit = unit
		}
		if specVo, ok := specVoMap[item.ItemId]; ok {
			item.SkuSpec = specVo
		}
		if category, ok := categoryMap[item.CategoryId]; ok {
			item.CategoryName = category.CategoryName
		}
		if group, ok := groupMp[item.ProductId]; ok {
			item.Groups = group
		}
	}
	if errInject := t.injectExtra(ctx, out); errInject != nil {
		return nil, errInject
	}

	return out, nil
}

// injectExtra 注入额外信息
func (t *SellerSkuListLogic) injectExtra(ctx context.Context, out *model.SellerSkuListOutput) error {
	for _, item := range out.Items {
		item.Extra = &model.SellerSkuListExtra{
			IsShowWarehouse: t.in.IsShowWarehouse,
			WarehouseId:     t.in.WarehouseId,
			IsShowDiscount:  t.in.IsShowDiscount,
			BuyerStoreId:    t.in.BuyerStoreId,
			DiscountMap:     make(map[int64]float64),
		}
	}
	itemIds := make([]uint64, 0, len(out.Items))
	for _, item := range out.Items {
		itemIds = append(itemIds, item.ItemId)
	}
	if t.in.IsShowWarehouse {
		warehouseItem, errWarehouseItem := service.WarehouseItem().Find(ctx, &model.WarehouseItemListInput{
			Where: do.WarehouseItem{
				WarehouseId: t.in.WarehouseId, ItemId: itemIds,
			},
		})
		if errWarehouseItem != nil {
			return errWarehouseItem
		}
		warehouseBase, errWarehouseBase := dao.WarehouseBase.Get(ctx, t.in.WarehouseId)
		if errWarehouseBase != nil {
			return errWarehouseBase
		}
		for _, item := range out.Items {
			for _, w := range warehouseItem {
				if item.ItemId == uint64(w.ItemId) {
					item.Extra.WarehouseItem = w
				}
			}
			item.Extra.WarehouseBase = warehouseBase
		}
	}
	// 计算协议价和会员价
	if t.in.IsShowDiscount {
		if err := service.StoreProtocolPrice().InjectSkuListExtra(ctx, out); err != nil {
			return err
		}
	}

	return nil
}

// getListOrderByPrice 价格排序
func (t *SellerSkuListLogic) getList(ctx context.Context) (*do.ProductItemListOutput, error) {
	switch t.in.Tag {
	case consts.SellerProductTagAtDiscount:

		return t.getListAtDiscount(ctx)
	case consts.SellerProductTagAtOffShelf:

		t.in.ProductStateId = []model.ProductStateEnum{
			consts.ProductStateIllegal,
			consts.ProductStateOffTheShelf,
		}
		return t.getListAtInSale(ctx, nil)
	case consts.SellerProductTagAtSoldOut:

		return t.getListAtSoldOut(ctx)
	}
	t.in.ProductStateId = []model.ProductStateEnum{}
	return t.getListAtInSale(ctx, nil)
}

// StatOrderSkuNum 统计交易商品数量
func (t *SellerSkuListLogic) StatOrderSkuNum(ctx context.Context, in *do.OrderItemListInput) (out []*model.StatOrderSkuNum, err error) {
	query := dao.OrderItem.Ctx(ctx).
		Group("item_id").
		Fields("item_id, sum(order_item_quantity) order_item_quantity").
		Order("order_item_quantity desc")

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// buildSearchQuery 构建搜索条件
func (t *SellerSkuListLogic) buildSearchQuery(ctx context.Context, query *do.ProductItemListInput, search, prefix string) {
	if search == "" {
		return
	}
	itemName := dao.ProductItem.Columns().ItemName
	categoryId := dao.ProductItem.Columns().CategoryId
	groupId := dao.ProductItem.Columns().GroupId
	if prefix != "" {
		itemName = prefix + dao.ProductItem.Columns().ItemName
		categoryId = prefix + dao.ProductItem.Columns().CategoryId
		groupId = prefix + dao.ProductItem.Columns().GroupId
	}

	cate, err := service.ProductCategory().Find(ctx, &do.ProductCategoryListInput{
		BaseList: ml.BaseList{
			WhereLike: []*ml.WhereExt{
				{
					Column: dao.ProductCategory.Columns().CategoryName,
					Val:    "%" + search + "%",
					Symbol: ml.LIKE,
				},
			},
		},
	})
	if err != nil {
		g.Log().Error(ctx, err)
	}
	cateIds := make([]uint, 0, len(cate))
	if cate != nil && len(cate) > 0 {
		for i := range cate {
			cateIds = append(cateIds, cate[i].CategoryId)
			leaf, errGetCategoryLeafs := service.ProductCategory().GetCategoryLeafs(ctx, cate[i].CategoryId)
			if errGetCategoryLeafs != nil {
				g.Log().Error(ctx, errGetCategoryLeafs)
			}
			if leaf != nil && len(*leaf) > 0 {
				cateIds = append(cateIds, *leaf...)
			}
		}
	}

	q := &do.ProductGroupListInput{
		BaseList: ml.BaseList{
			WhereLike: []*ml.WhereExt{
				{Column: dao.ProductGroup.Columns().GroupName, Val: "%" + search + "%", Symbol: ml.LIKE},
			},
		},
	}
	groupIds := make([]int64, 0, len(cate))
	if t.in.StoreId != 0 {
		q.BaseList.WhereExt = append(q.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.ProductGroup.Columns().StoreId, Val: t.in.StoreId, Symbol: ml.EQ,
		})
		group, errProductGroup := service.ProductGroup().Find(ctx, q)
		if errProductGroup != nil {
			g.Log().Error(ctx, errProductGroup)
		}
		if group != nil && len(group) > 0 {
			for i := range group {
				groupIds = append(groupIds, group[i].GroupId)
			}
		}
	}

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
			m := q.Builder()
			m = m.WhereOr(
				q.Builder().WhereLike(itemName, "%"+search+"%"),
			)
			if len(cateIds) > 0 {
				m = m.WhereOr(
					q.Builder().WhereIn(categoryId, cateIds),
				)
			}
			if len(groupIds) > 0 {
				m = m.WhereOr(
					q.Builder().WhereIn(groupId, groupIds),
				)
			}
			return q.Where(m)
		}),
		Symbol: ml.FIND_Func,
	})
}

// buildCommonQuery 构建公共查询条件
func (t *SellerSkuListLogic) buildCommonQuery(ctx context.Context, query *do.ProductItemListInput, prefix string) {
	if !g.IsEmpty(t.in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().SaleAt,
			Val:    t.in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(t.in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().SaleAt,
			Val:    t.in.EndTime,
			Symbol: ml.LT,
		})
	}
	if t.in.StoreId != 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().StoreId,
			Val:    t.in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(t.in.CategoryId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().CategoryId,
			Val:    t.in.CategoryId,
			Symbol: ml.IN,
		})
	}
	if len(t.in.ItemId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().ItemId,
			Val:    t.in.ItemId,
			Symbol: ml.IN,
		})
	}
	if len(t.in.ProductId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().ProductId,
			Val:    t.in.ProductId,
			Symbol: ml.IN,
		})
	}
	if len(t.in.ProductStateId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().ItemEnable,
			Val:    t.in.ProductStateId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(t.in.WarehouseId) && t.in.WarehouseId != 0 {
		sub := dao.WarehouseItem.Ctx(ctx).Fields(dao.WarehouseItem.Columns().ItemId).
			Where(dao.WarehouseItem.Columns().WarehouseId, t.in.WarehouseId)

		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductItem.Columns().ItemId,
			Val:    sub,
			Symbol: ml.IN,
		})
	}
}

// getListAtInSale 销售中
func (t *SellerSkuListLogic) getListAtInSale(ctx context.Context, query *do.ProductItemListInput) (*do.ProductItemListOutput, error) {
	if query == nil {
		query = &do.ProductItemListInput{
			BaseList: t.in.BaseList,
		}
	}

	t.buildSearchQuery(ctx, query, t.in.Search, "")

	t.buildCommonQuery(ctx, query, "")

	return service.ProductItem().List(ctx, query)
}

// getListAtSoldOut SoldOut
func (t *SellerSkuListLogic) getListAtSoldOut(ctx context.Context) (*do.ProductItemListOutput, error) {
	query := &do.ProductItemListInput{
		BaseList: t.in.BaseList,
	}

	t.buildSearchQuery(ctx, query, t.in.Search, "")

	t.buildCommonQuery(ctx, query, "")

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.ProductItem.Columns().ItemQuantity,
		Val:    0,
		Symbol: ml.EQ,
	})
	return service.ProductItem().List(ctx, query)
}

// getListAtSoldOut SoldOut
func (t *SellerSkuListLogic) getListAtDiscount(ctx context.Context) (*do.ProductItemListOutput, error) {
	query := &do.ProductItemListInput{
		BaseList: t.in.BaseList,
	}
	query.Order = []*ml.BaseOrder{
		{
			Sidx: "pi." + query.BaseList.Sidx,
			Sort: t.in.Sort,
		},
	}
	query.BaseList.Sidx = ""

	t.buildSearchQuery(ctx, query, t.in.Search, "pi.")

	t.buildCommonQuery(ctx, query, "pi.")

	return t.findListAtDiscount(ctx, query)
}

// findListAtDiscount 查询有折扣的商品
func (t *SellerSkuListLogic) findListAtDiscount(ctx context.Context, in *do.ProductItemListInput) (out *do.ProductItemListOutput, err error) {

	sub := dao.ProductItem.DB().Model("pt_product_item pi").Safe().Ctx(ctx).
		InnerJoin("marketing_activity_item mi", "pi.item_id = mi.item_id")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out = &do.ProductItemListOutput{}
	out.Page = in.Page
	out.Size = in.Size
	out.Items = make([]*entity.ProductItem, 0)
	// 查询记录总数
	count, err1 := sub.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub = sub.Fields("pi.*")

	// 排序
	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
		}
	}

	// 分页
	sub = sub.Page(in.Page, in.Size)

	// 对象转换
	if err := sub.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

type (
	SellerSpuListLogic struct {
		in *model.SellerSpuListInput
	}
	StatSpuNum struct {
		ProductId uint64  `json:"product_id"` // 商品编号
		Num       float64 `json:"num"`        // 商品数量
	}
)

func NewSellerSpuListLogic(in *model.SellerSpuListInput) *SellerSpuListLogic {
	return &SellerSpuListLogic{in: in}
}

func (t *SellerSpuListLogic) Do(ctx context.Context) (*model.SellerSpuListOutput, error) {
	productIndexes, errProductIndex := t.getList(ctx)
	if errProductIndex != nil {
		return nil, errProductIndex
	}

	out := &model.SellerSpuListOutput{}
	errScan := gconv.Scan(productIndexes, &out)
	if errScan != nil {
		return nil, errScan
	}
	if len(productIndexes.Items) == 0 {
		return out, nil
	}

	pIds := make([]uint64, 0, len(productIndexes.Items))
	categoryIds := make([]uint, 0, len(productIndexes.Items))
	for _, item := range productIndexes.Items {
		pIds = append(pIds, item.ProductId)
		categoryIds = append(categoryIds, item.CategoryId)
	}

	stat, errStat := t.StatOrderSkuNum(ctx, pIds)
	if errStat != nil {
		return nil, errStat
	}

	stat1, errStat1 := t.StatProductQuantity(ctx, pIds)
	if errStat1 != nil {
		return nil, errStat1
	}

	categoryMap, errCategoryMap := service.ProductCategory().GetCategoryMp(ctx, categoryIds)
	if errCategoryMap != nil {
		return nil, errCategoryMap
	}

	groupMp, errGroup := service.ProductGroup().GetGroupMp(ctx, pIds)
	if errGroup != nil {
		return nil, errGroup
	}

	for _, item := range out.Items {
		for _, statItem := range stat {
			if item.ProductId == statItem.ProductId {
				item.ProductSaleNum = statItem.Num
				break
			}
		}
		for _, statItem := range stat1 {
			if item.ProductId == statItem.ProductId {
				item.ProductQuantity = statItem.Num
				break
			}
		}
		if _, ok := categoryMap[item.CategoryId]; ok {
			item.CategoryName = categoryMap[item.CategoryId].CategoryName
		}
		if _, ok := groupMp[item.ProductId]; ok {
			item.Groups = groupMp[item.ProductId]
		}
	}
	if err := t.injectTags(ctx, out); err != nil {
		return nil, err
	}
	if err := t.injectWarehouse(ctx, out); err != nil {
		return nil, err
	}
	if err := t.injectStockAlert(ctx, out); err != nil {
		return nil, err
	}
	if t.in.IsContainSku {
		for _, item := range out.Items {
			skuInput := &model.SellerSkuListInput{
				BaseList: ml.BaseList{
					Page: 1, Size: 1000,
				},
				ProductId:      []uint64{item.ProductId},
				ProductStateId: []model.ProductStateEnum{consts.ProductStateNormal},
			}
			skuList, errSkuList := NewSellerSkuListLogic(skuInput).Do(ctx)
			if errSkuList != nil {
				return nil, errSkuList
			}
			if len(skuList.Items) > 0 {
				item.Skus = skuList.Items
			}
		}
	}

	return out, nil
}
func (t *SellerSpuListLogic) injectTags(ctx context.Context, in *model.SellerSpuListOutput) error {
	pIds := make([]uint64, 0, len(in.Items))
	for _, item := range in.Items {
		pIds = append(pIds, item.ProductId)
	}
	type tmp struct {
		ProductId uint64 `json:"product_id"`
		entity.ProductTag
	}
	res := make([]*tmp, 0)
	err := dao.ProductBindTag.Ctx(ctx).As("pbt").InnerJoin(dao.ProductTag.Table(), "pt", "pt.id = pbt.tag_id").
		WhereIn("pbt.product_id", pIds).
		Fields("pbt.product_id,pt.*").Scan(&res)
	if err != nil {
		return err
	}
	tagMp := make(map[uint64][]*entity.ProductTag, len(res))
	for _, item := range res {
		tagMp[item.ProductId] = append(tagMp[item.ProductId], &item.ProductTag)
	}

	for _, item := range in.Items {
		if _, ok := tagMp[item.ProductId]; ok {
			item.Tags = tagMp[item.ProductId]
		}
	}
	return nil
}
func (t *SellerSpuListLogic) injectWarehouse(ctx context.Context, in *model.SellerSpuListOutput) error {
	pIds := make([]uint64, 0, len(in.Items))
	for _, item := range in.Items {
		pIds = append(pIds, item.ProductId)
	}
	type tmp struct {
		ProductId uint64 `json:"product_id"`
		entity.WarehouseBase
	}
	res := make([]*tmp, 0)
	err := dao.WarehouseItem.Ctx(ctx).As("wi").InnerJoin(dao.WarehouseBase.Table(), "wb", "wb.id = wi.warehouse_id").
		WhereIn("wi.product_id", pIds).
		Where("wb.store_id = ?", t.in.StoreId).
		Where("wi.store_id = ?", t.in.StoreId).
		Group("wi.product_id,wb.id").
		Fields("wi.product_id,wb.id,(array_agg(wb.name))[1] as name").Scan(&res)
	if err != nil {
		return err
	}
	mp := make(map[uint64][]*entity.WarehouseBase, len(res))
	for _, item := range res {
		mp[item.ProductId] = append(mp[item.ProductId], &item.WarehouseBase)
	}

	for _, item := range in.Items {
		if _, ok := mp[item.ProductId]; ok {
			item.Warehouses = mp[item.ProductId]
		}
	}
	return nil
}
func (t *SellerSpuListLogic) injectStockAlert(ctx context.Context, in *model.SellerSpuListOutput) error {
	pIds := make([]uint64, 0, len(in.Items))
	for _, item := range in.Items {
		pIds = append(pIds, item.ProductId)
	}
	type tmp struct {
		ProductId uint64 `json:"product_id"`
	}
	res := make([]*tmp, 0)
	err := dao.ProductItem.Ctx(ctx).
		WhereIn(dao.ProductItem.Columns().ProductId, pIds).
		Where(
			g.Model().Builder().WhereOr(
				g.Model().Builder().WhereGT(dao.ProductItem.Columns().ItemMinQuantity, 0).Where("item_quantity<= item_min_quantity"),
			).WhereOr(
				g.Model().Builder().WhereGT(dao.ProductItem.Columns().ItemMaxQuantity, 0).Where("item_quantity>=item_max_quantity"),
			),
		).Group(dao.ProductItem.Columns().ProductId).Fields(dao.ProductItem.Columns().ProductId).Scan(&res)
	if err != nil {
		return err
	}

	mp := make(map[uint64]bool, len(res))
	for _, item := range res {
		mp[item.ProductId] = true
	}

	for _, item := range in.Items {
		if _, ok := mp[item.ProductId]; ok {
			item.IsStockAlert = true
		}
	}
	return nil
}

// StatOrderSkuNum 统计交易商品数量
func (t *SellerSpuListLogic) StatOrderSkuNum(ctx context.Context, pIds []uint64) (out []*StatSpuNum, err error) {
	in := &do.OrderItemListInput{
		Where: do.OrderItem{ProductId: pIds},
	}
	query := dao.OrderItem.Ctx(ctx).
		Group("product_id").
		Fields("product_id, sum(order_item_quantity) num").
		Order("num desc")

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// StatProductQuantity 统计商品库存
func (t *SellerSpuListLogic) StatProductQuantity(ctx context.Context, pIds []uint64) (out []*StatSpuNum, err error) {
	in := &do.OrderItemListInput{
		Where: do.OrderItem{ProductId: pIds},
	}
	query := dao.ProductItem.Ctx(ctx).
		Group("product_id").
		Fields("product_id, sum(item_quantity) num").
		Order("num desc")

	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}

// getListOrderByPrice 价格排序
func (t *SellerSpuListLogic) getList(ctx context.Context) (*do.ProductIndexListOutput, error) {
	in := t.buildQuery(ctx)

	query := dao.ProductIndex.Ctx(ctx).As("px")
	isGroup := false
	if !g.IsEmpty(t.in.Search) || t.hasFlag(NoStock) && !t.hasFlag(Stock) || !t.hasFlag(NoStock) && t.hasFlag(Stock) {
		query = query.InnerJoin(dao.ProductItem.Table(), "pi", "px.product_id = pi.product_id")
		isGroup = true
	}

	if t.hasFlag(NoDescFlag) {
		query = query.InnerJoin(dao.ProductInfo.Table(), "pf", "px.product_id = pf.product_id")
	}
	if !g.IsEmpty(t.in.ProductTagId) {
		query = query.InnerJoin(dao.ProductBindTag.Table(), "pbt", "px.product_id = pbt.product_id")
		isGroup = true
	}
	if !g.IsEmpty(t.in.WarehouseId) {
		query = query.InnerJoin(dao.WarehouseItem.Table(), "wi", "px.product_id = wi.product_id")
		isGroup = true
	}
	if !g.IsEmpty(t.in.GroupId) {
		query = query.InnerJoin(dao.ProductSpuGroup.Table(), "psg", "px.product_id = psg.product_id")
		isGroup = true
	}
	if isGroup {
		query = query.Group("px.product_id")
	}

	query = query.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out := &do.ProductIndexListOutput{
		Items: make([]*entity.ProductIndex, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Fields("px.*").Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}

// getListAtInSale 销售中
func (t *SellerSpuListLogic) buildQuery(ctx context.Context) *do.ProductIndexListInput {
	in := &do.ProductIndexListInput{
		BaseList: t.in.BaseList,
	}
	switch t.in.Tag {
	case consts.SellerProductTagAtDiscount:

	case consts.SellerProductTagAtOffShelf:

		t.in.ProductStateId = []model.ProductStateEnum{
			consts.ProductStateIllegal,
			consts.ProductStateOffTheShelf,
		}
	case consts.SellerProductTagAtInSale:
		t.in.ProductStateId = []model.ProductStateEnum{
			consts.ProductStateNormal,
		}
	case consts.SellerProductTagAtSoldOut:
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "pi." + dao.ProductItem.Columns().ItemQuantity,
			Val:    0,
			Symbol: ml.EQ,
		})
	}
	t.buildSearchQuery(ctx, in)
	t.buildCommonQuery(ctx, in)

	if !g.IsEmpty(t.in.WarehouseId) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "wi." + dao.WarehouseItem.Columns().WarehouseId,
			Val:    t.in.WarehouseId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(t.in.GroupId) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "psg." + dao.ProductSpuGroup.Columns().GroupId,
			Val:    t.in.GroupId,
			Symbol: ml.IN,
		})
	}
	if !g.IsEmpty(t.in.ProductTagId) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "pbt." + dao.ProductBindTag.Columns().TagId,
			Val:    t.in.ProductTagId,
			Symbol: ml.IN,
		})
	}
	if t.hasFlag(NoImageFlag) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().ProductImage,
			Val:    "",
			Symbol: ml.EQ,
		})
	}
	if t.hasFlag(NoDescFlag) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "pf." + dao.ProductInfo.Columns().ProductDetail,
			Val:    "",
			Symbol: ml.EQ,
		})
	}

	if t.hasFlag(NoStock) && !t.hasFlag(Stock) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "pi." + dao.ProductItem.Columns().ItemQuantity,
			Val:    0,
			Symbol: ml.LE,
		})
	}
	if t.hasFlag(Stock) && !t.hasFlag(NoStock) {
		in.BaseList.WhereExt = append(in.BaseList.WhereExt, &ml.WhereExt{
			Column: "pi." + dao.ProductItem.Columns().ItemQuantity,
			Val:    0,
			Symbol: ml.GT,
		})
	}
	return in
}

// buildSearchQuery 构建搜索条件
func (t *SellerSpuListLogic) buildSearchQuery(ctx context.Context, query *do.ProductIndexListInput) {
	if t.in.Search == "" {
		return
	}

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
			m := q.Builder()
			m = m.WhereOr(
				q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemName, "%"+t.in.Search+"%"),
			).WhereOr(
				q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemNumber, "%"+t.in.Search+"%"),
			).WhereOr(
				q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemShort, "%"+t.in.Search+"%"),
			).WhereOr(
				q.Builder().WhereLike("px."+dao.ProductIndex.Columns().ProductNameIndex, "%"+t.in.Search+"%"),
			)
			return q.Where(m)
		}),
		Symbol: ml.FIND_Func,
	})
}

// buildCommonQuery 构建公共查询条件
func (t *SellerSpuListLogic) buildCommonQuery(ctx context.Context, query *do.ProductIndexListInput) {
	if !g.IsEmpty(t.in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().SaleAt,
			Val:    t.in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(t.in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().SaleAt,
			Val:    t.in.EndTime,
			Symbol: ml.LT,
		})
	}
	if t.in.StoreId != 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().StoreId,
			Val:    t.in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(t.in.CategoryId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().CategoryId,
			Val:    t.in.CategoryId,
			Symbol: ml.IN,
		})
	}
	if len(t.in.ProductId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().ProductId,
			Val:    t.in.ProductId,
			Symbol: ml.IN,
		})
	}
	if len(t.in.ProductStateId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "px." + dao.ProductIndex.Columns().ProductStateId,
			Val:    t.in.ProductStateId,
			Symbol: ml.IN,
		})
	}
}
func (t *SellerSpuListLogic) hasFlag(flag string) bool {
	if len(t.in.OtherFlag) == 0 {
		return false
	}
	for _, v := range t.in.OtherFlag {
		if v == flag {
			return true
		}
	}
	return false
}

//
//// getListAtSoldOut SoldOut
//func (t *SellerSpuListLogic) getListAtSoldOut(ctx context.Context) (*do.ProductIndexListOutput, error) {
//	query := &do.ProductIndexListInput{
//		BaseList: t.in.BaseList,
//	}
//
//	t.buildSearchQuery(ctx, query, t.in.Search, "px.")
//
//	t.buildCommonQuery(ctx, query, "px.")
//
//	return t.findListAtSoldOut(ctx, query)
//}
//
//// findListAtDiscount 查询有折扣的商品
//func (t *SellerSpuListLogic) findListAtSoldOut(ctx context.Context, in *do.ProductIndexListInput) (out *do.ProductIndexListOutput, err error) {
//
//	sub := dao.ProductIndex.Ctx(ctx).As("px").
//		InnerJoin(dao.ProductItem.Table(), "pi", "pi.product_id = px.product_id and pi.item_quantity=0")
//
//	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)
//
//	out = &do.ProductIndexListOutput{}
//	out.Page = in.Page
//	out.Size = in.Size
//	out.Items = make([]*entity.ProductIndex, 0)
//	// 查询记录总数
//	count, err1 := sub.Count()
//	if err1 != nil {
//		return out, err1
//	}
//
//	out.Records = count
//	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))
//
//	sub = sub.Fields("px.*")
//
//	// 排序
//	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
//	if len(in.Order) > 0 {
//		for _, it := range in.Order {
//			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
//		}
//	}
//
//	// 分页
//	sub = sub.Page(in.Page, in.Size)
//
//	// 对象转换
//	if err := sub.Scan(&out.Items); err != nil {
//		return out, err
//	}
//
//	return out, nil
//}
//
//// getListAtSoldOut SoldOut
//func (t *SellerSpuListLogic) getListAtDiscount(ctx context.Context) (*do.ProductIndexListOutput, error) {
//	query := &do.ProductIndexListInput{
//		BaseList: t.in.BaseList,
//	}
//	query.Order = []*ml.BaseOrder{
//		{
//			Sidx: "px." + query.BaseList.Sidx,
//			Sort: t.in.Sort,
//		},
//	}
//	query.BaseList.Sidx = ""
//
//	t.buildSearchQuery(ctx, query, t.in.Search, "px.")
//
//	t.buildCommonQuery(ctx, query, "px.")
//
//	return t.findListAtDiscount(ctx, query)
//}
//
//// findListAtDiscount 查询有折扣的商品
//func (t *SellerSpuListLogic) findListAtDiscount(ctx context.Context, in *do.ProductIndexListInput) (out *do.ProductIndexListOutput, err error) {
//
//	sub := dao.ProductItem.Ctx(ctx).As("px").
//		InnerJoin("marketing_activity_item mi", "px.product_id = mi.product_id")
//
//	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)
//
//	out = &do.ProductIndexListOutput{}
//	out.Page = in.Page
//	out.Size = in.Size
//	out.Items = make([]*entity.ProductIndex, 0)
//	// 查询记录总数
//	count, err1 := sub.Count()
//	if err1 != nil {
//		return out, err1
//	}
//
//	out.Records = count
//	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))
//
//	sub = sub.Fields("px.*")
//
//	// 排序
//	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
//	if len(in.Order) > 0 {
//		for _, it := range in.Order {
//			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
//		}
//	}
//
//	// 分页
//	sub = sub.Page(in.Page, in.Size)
//
//	// 对象转换
//	if err := sub.Scan(&out.Items); err != nil {
//		return out, err
//	}
//
//	return out, nil
//}
