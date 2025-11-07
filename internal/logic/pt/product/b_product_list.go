package product

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"math"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type (
	BuyerSkuListLogic struct {
		in *model.BuyerSkuListInput
	}
)

func NewBuyerSkuListLogic(in *model.BuyerSkuListInput) *BuyerSkuListLogic {
	return &BuyerSkuListLogic{in: in}
}

func (t *BuyerSkuListLogic) Do(ctx context.Context) (*model.BuyerSkuListOutput, error) {
	productItems, errProductItem := t.getList(ctx)
	if errProductItem != nil {
		return nil, errProductItem
	}
	out := &model.BuyerSkuListOutput{}
	if errScan := gconv.Scan(productItems, &out); errScan != nil {
		return nil, errScan
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	itemIds := make([]uint64, 0, len(productItems.Items))
	for _, item := range productItems.Items {
		itemIds = append(itemIds, item.ItemId)
	}

	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMapForBuyer(ctx, itemIds)
	if errProductUnit != nil {
		return nil, errProductUnit
	}

	specVoMap, errSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errSpecVoMap != nil {
		return nil, errSpecVoMap
	}

	query := &do.OrderItemListInput{
		Where: do.OrderItem{ItemId: itemIds},
	}
	stat, errStat := t.StatOrderSkuNum(ctx, query)
	if errStat != nil {
		return nil, errStat
	}
	for _, item := range out.Items {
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
	}

	return out, nil
}

// getListOrderByPrice 价格排序
func (t *BuyerSkuListLogic) getList(ctx context.Context) (*do.ProductItemListOutput, error) {
	switch t.in.Tag {
	case consts.SellerProductTagAtDiscount:

		return t.getListAtDiscount(ctx)
	case consts.SellerProductTagAtOffShelf:
		return t.getListAtInSale(ctx, nil)
	case consts.SellerProductTagAtSoldOut:

		return t.getListAtSoldOut(ctx)
	}
	return t.getListAtInSale(ctx, nil)
}

// StatOrderSkuNum 统计交易商品数量
func (t *BuyerSkuListLogic) StatOrderSkuNum(ctx context.Context, in *do.OrderItemListInput) (out []*model.StatOrderSkuNum, err error) {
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
func (t *BuyerSkuListLogic) buildSearchQuery(ctx context.Context, query *do.ProductItemListInput, search, prefix string) {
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
func (t *BuyerSkuListLogic) buildCommonQuery(ctx context.Context, query *do.ProductItemListInput, prefix string) {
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
}

// getListAtInSale 销售中
func (t *BuyerSkuListLogic) getListAtInSale(ctx context.Context, query *do.ProductItemListInput) (*do.ProductItemListOutput, error) {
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
func (t *BuyerSkuListLogic) getListAtSoldOut(ctx context.Context) (*do.ProductItemListOutput, error) {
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
func (t *BuyerSkuListLogic) getListAtDiscount(ctx context.Context) (*do.ProductItemListOutput, error) {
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
func (t *BuyerSkuListLogic) findListAtDiscount(ctx context.Context, in *do.ProductItemListInput) (out *do.ProductItemListOutput, err error) {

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
	BuyerSpuListLogic struct {
		in *model.BuyerSpuListInput
	}
	//StatSpuNum struct {
	//	ProductId uint64 `json:"product_id"` // 商品编号
	//	Num       uint   `json:"num"`        // 商品数量
	//}
)

func NewBuyerSpuListLogic(in *model.BuyerSpuListInput) *BuyerSpuListLogic {
	return &BuyerSpuListLogic{in: in}
}

func (t *BuyerSpuListLogic) GetSpuCount(ctx context.Context) (int, error) {
	query := &do.ProductIndexListInput{
		BaseList: t.in.BaseList,
	}
	query.BaseList.Sidx = ""

	m := t.buildProductModel(ctx)

	sub2 := g.Model("? as a", m).Safe().Ctx(ctx)

	// 查询记录总数
	count, err1 := sub2.Count()
	if err1 != nil {
		return 0, err1
	}

	return count, nil
}
func (t *BuyerSpuListLogic) GetSpuList(ctx context.Context) (*model.BuyerSpuListOutput, error) {
	productIndexes, errProductIndex := t.getList(ctx)
	if errProductIndex != nil {
		return nil, errProductIndex
	}

	// 按照商品SPU级别，过滤掉不可见的商品
	//filterProducts, errScope := service.ProductIndex().DealReleaseScopeForBuyer(ctx, productIndexes.Items)
	//if errScope != nil {
	//	return nil, errScope
	//}
	//productIndexes.Items = make([]*entity.ProductIndex, 0)
	//for _, item := range filterProducts {
	//	productIndexes.Items = append(productIndexes.Items, item)
	//}
	//if productIndexes.Records >= productIndexes.Size {
	//	productIndexes.Records = productIndexes.Records - (productIndexes.Size - len(filterProducts))
	//} else {
	//	productIndexes.Records = len(filterProducts)
	//}
	//productIndexes.Total = int(math.Ceil(float64(productIndexes.Records) / float64(productIndexes.Size)))

	out := &model.BuyerSpuListOutput{}
	errScan := gconv.Scan(productIndexes, &out)
	if errScan != nil {
		return nil, errScan
	}
	if len(productIndexes.Items) == 0 {
		return out, nil
	}

	groupIds := make([]int64, 0)
	pIds := make([]uint64, 0, len(productIndexes.Items))
	for _, item := range productIndexes.Items {
		pIds = append(pIds, item.ProductId)
		groupIds = append(groupIds, int64(item.GroupId))
	}

	//根据自定义分组，获取商城分组
	groupStoreId := 0
	scope := ""
	if g.IsEmpty(t.in.StoreId) && t.in.StoreId == 0 {
		//商城展示的商品分组
		groupStoreId = 0
		scope = "ALL"
	} else {
		//店铺展示的商品分组
		groupStoreId = int(t.in.StoreId)
	}
	groupTree, errGet := service.ProductGroup().GetTree(ctx, &model.GroupTreeInput{
		StoreId: uint(groupStoreId), Scope: scope}, 0)
	if errGet != nil {
		return out, errGet
	}
	groupIdRootMp, errGroupIdRootMp := service.ProductGroup().GetProductGroupRootMp(groupTree, groupIds)
	if errGroupIdRootMp != nil {
		return out, errGroupIdRootMp
	}

	stat, errStat := t.StatOrderSkuNum(ctx, pIds)
	if errStat != nil {
		return nil, errStat
	}

	stat1, errStat1 := t.StatProductQuantity(ctx, pIds)
	if errStat1 != nil {
		return nil, errStat1
	}
	for _, item := range out.Items {
		//获取商城分组
		if mallGroupId, ok := groupIdRootMp[int64(item.GroupId)]; !ok {
			item.MallGroupId = item.GroupId
		} else {
			item.MallGroupId = int(mallGroupId)
		}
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
	}
	if t.in.IsContainSku {
		for _, item := range out.Items {
			skuInput := &model.BuyerSkuListInput{
				BaseList: ml.BaseList{
					Page: 1, Size: 1000,
				},
				ProductId:      []uint64{item.ProductId},
				ProductStateId: []model.ProductStateEnum{consts.ProductStateNormal},
			}
			skuList, errSkuList := NewBuyerSkuListLogic(skuInput).Do(ctx)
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

// StatOrderSkuNum 统计交易商品数量
func (t *BuyerSpuListLogic) StatOrderSkuNum(ctx context.Context, pIds []uint64) (out []*StatSpuNum, err error) {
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
func (t *BuyerSpuListLogic) StatProductQuantity(ctx context.Context, pIds []uint64) (out []*StatSpuNum, err error) {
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

// getList 排序
func (t *BuyerSpuListLogic) getList(ctx context.Context) (*do.ProductIndexListOutput, error) {
	switch t.in.Sidx {
	//case consts.ProductOrderByPrice:
	//	// 价格排序
	//case consts.ProductOrderBySaleNum:
	//	// 销量排序
	//case consts.ProductOrderByEvaluate:
	//	// 平均排序
	//case dao.StoreFavoritesProduct.Columns().UpdatedAt:

	//case consts.ProductOrderByComprehensive:
	// 综合排序
	//return t.getListOrderBySaleNum(ctx)
	}
	return t.getListOrderBySaleNum(ctx)
}

func (t *BuyerSpuListLogic) getListOrderBySaleNum(ctx context.Context) (*do.ProductIndexListOutput, error) {
	query := &do.ProductIndexListInput{
		BaseList: t.in.BaseList,
	}
	query.BaseList.Sidx = ""

	sub := dao.ProductIndex.Ctx(ctx).As("pt")
	sub2 := dao.ProductIndex.Ctx(ctx).As("pt")
	if g.IsEmpty(t.in.BuyerStoreId) {

		sub = dao.ProductIndex.Ctx(ctx).As("pt").
			LeftJoin("trade_order_item oi ON pt.product_id = oi.product_id").
			Group("pt.product_id").
			Fields("pt.*, COALESCE(SUM(oi.order_item_quantity), 0) AS total_sales").
			Order("total_sales DESC").OrderDesc("pt.product_order")
		sub = t.buildQueryModel(ctx, sub)

		sub2 = dao.ProductIndex.Ctx(ctx).As("pt")
		sub2 = t.buildQueryModel(ctx, sub2)
	} else {

		m := t.buildProductModel(ctx)

		sub = g.Model("? as a", m).Safe().Ctx(ctx).
			InnerJoin(dao.ProductIndex.Table(), "pt", "a.product_id = pt.product_id").
			LeftJoin("trade_order_item oi ON pt.product_id = oi.product_id").
			Group("pt.product_id").
			Fields("pt.*, COALESCE(SUM(oi.order_item_quantity), 0) AS total_sales").
			Order("total_sales DESC").OrderDesc("pt.product_order")

		sub2 = g.Model("? as a", m).Safe().Ctx(ctx)
	}

	out := &do.ProductIndexListOutput{}
	out.Page = t.in.Page
	out.Size = t.in.Size
	out.Items = make([]*entity.ProductIndex, 0)

	sub2 = ml.BuildWhere(sub2, query.WhereLike, query.WhereExt)
	// 查询记录总数
	count, err1 := sub2.Count()
	if err1 != nil {
		return out, err1
	}
	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub = ml.BuildWhere(sub, query.WhereLike, query.WhereExt)
	sub = sub.Page(out.Page, out.Size)
	// 对象转换
	if err := sub.Scan(&out.Items); err != nil {
		return nil, err
	}

	return out, nil
}

// getListOrderBySaleNum 销量排序
// SELECT
//
//	pi.product_id ,count(rs.item_scope_id),"min"(rs.scope_opt),"array_agg"(rs.scope_val)
//
// FROM
//
//	pt_product_index AS pi
//	LEFT JOIN pt_product_release_scope AS rs ON pi.product_id = rs.product_id
//
// WHERE
//
//	(
//	  rs.item_scope_id IS NULL
//	  OR (
//	    rs.scope_obj = 'store'
//	  )
//	)
//	AND ( pi.product_state_id IN ( 1001 ) )
//	AND ( "pi"."store_id" = 1060 )
//
// GROUP BY
// pi.product_id
// HAVING  (min ( rs.scope_opt ) IS NULL)  OR
//
//	( min ( rs.scope_opt ) = 'NOT' AND 1061 != all("array_agg"(rs.scope_val))  )
//	OR (  min ( rs.scope_opt ) = 'IN' AND 1061 = any("array_agg"(rs.scope_val)) );
//
// # UNION
//
// SELECT
//
//	rs.product_id, ( ARRAY_AGG ( rs.scope_opt ) ) [ 1 ] AS scope_opt,
//	  ARRAY_AGG ( rs.scope_val ) AS tag_ids , count(ct.tag_id) as ct_num, count(ct2.tag_id) as ct2_num,"min"(rs.scope_opt)
//
// FROM
//
//	pt_product_index AS pi
//	INNER JOIN pt_product_release_scope AS rs ON pi.product_id = rs.product_id
//	left JOIN shop_store_customer_tag AS ct ON ct.tag_id = rs.scope_val and ct.store_id = 1060 AND ct.buyer_store_id = 1061 and rs.scope_opt = 'IN'
//	left JOIN shop_store_customer_tag AS ct2 ON ct2.tag_id = rs.scope_val and ct2.store_id = 1060 AND ct2.buyer_store_id = 1061  and rs.scope_opt = 'NOT'
//
// WHERE
//
//	rs.scope_obj = 'tag'
//	AND ( pi.product_state_id IN ( 1001 ) )
//	AND ( "pi"."store_id" = 1060 )
//
// GROUP BY
// rs.product_id
//
// HAVING  ( min ( rs.scope_opt ) = 'NOT' AND count(ct2.tag_id)=0 )
//
//	OR ( ( ARRAY_AGG ( rs.scope_opt ) ) [ 1 ] = 'IN' AND count(ct.tag_id) > 0 );
func (t *BuyerSpuListLogic) buildProductModel(ctx context.Context) *gdb.Model {
	query := &do.ProductIndexListInput{
		BaseList: t.in.BaseList,
	}
	query.BaseList.Sidx = ""

	leftCustomerTagWhere := "ct.tag_id = rs.scope_val and rs.scope_obj = 'tag'"
	if !g.IsEmpty(t.in.StoreId) {
		leftCustomerTagWhere += fmt.Sprintf(" AND ct.store_id = %d", t.in.StoreId)
	}
	if !g.IsEmpty(t.in.BuyerStoreId) {
		leftCustomerTagWhere += fmt.Sprintf(" AND ct.buyer_store_id = %d", t.in.BuyerStoreId)
	}

	m1 := dao.ProductIndex.Ctx(ctx).As("pt").
		Fields("pt."+dao.ProductIndex.Columns().ProductId).
		LeftJoin(dao.ProductReleaseScope.Table(), "rs", "pt.product_id = rs.product_id").
		LeftJoin(dao.ProductReleaseScope.Table(), "rs2", "rs.item_scope_id = rs2.item_scope_id AND rs2.scope_obj = 'store'  AND rs2.scope_opt = 'IN'").
		LeftJoin(dao.StoreCustomerTag.Table(), "ct", leftCustomerTagWhere).
		LeftJoin(dao.StoreTag.Table(), "st", "ct.tag_id = st.tag_id AND st.tag_state=10").
		Group("pt."+dao.ProductIndex.Columns().ProductId).
		Where(
			g.Model().Builder().WhereOr(
				g.Model().Builder().WhereNull("rs."+dao.ProductReleaseScope.Columns().ItemScopeId),
			).WhereOr(
				g.Model().Builder().Where("rs."+dao.ProductReleaseScope.Columns().ScopeOpt, "IN"),
			),
		).
		Having(`(min(rs.item_scope_id) IS NULL) OR 
            ( 'tag' = ANY ( ARRAY_AGG ( rs.scope_obj ) ) AND COUNT ( st.tag_id ) > 0 ) OR 
            ( 'store' = ANY ( ARRAY_AGG ( rs.scope_obj ) ) AND ? = ANY ( ARRAY_AGG ( COALESCE(rs2.scope_val, 0) ) ) )`,
			t.in.BuyerStoreId,
		)

	m1 = t.buildQueryModel(ctx, m1)

	m2 := dao.ProductIndex.Ctx(ctx).As("pt").
		Fields("pt."+dao.ProductIndex.Columns().ProductId).
		InnerJoin(dao.ProductReleaseScope.Table(), "rs", "pt.product_id = rs.product_id").
		LeftJoin(dao.ProductReleaseScope.Table(), "rs2", "rs.item_scope_id = rs2.item_scope_id and rs2.scope_obj='store' AND rs2.scope_opt = 'NOT'").
		LeftJoin(dao.StoreCustomerTag.Table(), "ct", leftCustomerTagWhere).
		LeftJoin(dao.StoreTag.Table(), "st", "ct.tag_id = st.tag_id AND st.tag_state=10").
		Where("rs."+dao.ProductReleaseScope.Columns().ScopeOpt, "NOT").
		Group("pt."+dao.ProductIndex.Columns().ProductId).
		Having("(COUNT(st.tag_id) = 0) AND ( COUNT(rs2.scope_val) = 0 OR ? != ALL( array_agg( COALESCE( rs2.scope_val, 0 ) )))", t.in.BuyerStoreId)

	m2 = t.buildQueryModel(ctx, m2)

	return g.Model().Union(m1, m2)
}

// buildCommonQuery 构建公共查询条件
func (t *BuyerSpuListLogic) buildQueryModel(ctx context.Context, in *gdb.Model) *gdb.Model {
	in = in.WhereIn("pt."+dao.ProductIndex.Columns().ProductStateId, consts.ProductStateNormal)

	if !g.IsEmpty(t.in.StartTime) {
		in = in.WhereGTE("pt."+dao.ProductIndex.Columns().SaleAt, t.in.StartTime)
	}
	if !g.IsEmpty(t.in.EndTime) {
		in = in.WhereLT("pt."+dao.ProductIndex.Columns().SaleAt, t.in.EndTime)
	}
	if t.in.StoreId != 0 {
		in = in.Where("pt."+dao.ProductIndex.Columns().StoreId, t.in.StoreId)
	}
	if len(t.in.CategoryId) > 0 {
		in = in.Where("pt."+dao.ProductIndex.Columns().CategoryId, t.in.CategoryId)
	}
	if len(t.in.ProductId) > 0 {
		in = in.WhereIn("pt."+dao.ProductIndex.Columns().ProductId, t.in.ProductId)
	}
	// 新的商品分组过滤条件
	if len(t.in.GroupId) > 0 {
		leafGroup, _ := service.ProductGroup().GetGroupLeafsForBuyer(ctx, &model.GroupTreeInputForBuyer{
			StoreId: t.in.StoreId,
			GroupId: int64(t.in.GroupId[0]),
		})
		*leafGroup = append(*leafGroup, int64(t.in.GroupId[0]))
		in = in.InnerJoin(dao.ProductSpuGroup.Table(), "sg1", "sg1.product_id = pt.product_id").
			WhereIn("sg1."+dao.ProductSpuGroup.Columns().GroupId, *leafGroup)
	}
	// 商城商品分组过滤条件
	if len(t.in.MallGroupId) > 0 {
		leafGroup, _ := service.ProductGroup().GetGroupLeafsForBuyer(ctx, &model.GroupTreeInputForBuyer{
			Scope:   "ALL", //内置分组，和所有供应商分组
			GroupId: int64(t.in.MallGroupId[0]),
		})
		*leafGroup = append(*leafGroup, int64(t.in.MallGroupId[0]))

		in = in.InnerJoin(dao.ProductSpuGroup.Table(), "sg2", "sg2.product_id = pt.product_id").
			WhereIn("sg2."+dao.ProductSpuGroup.Columns().GroupId, *leafGroup)
	}
	// 新的商品标签过滤条件
	if len(t.in.TagId) > 0 {
		in = in.InnerJoin(dao.ProductBindTag.Table(), "bt", "bt.product_id = pt.product_id").
			WhereIn("bt."+dao.ProductBindTag.Columns().TagId, t.in.TagId)
	}
	// 过滤收藏商品
	if t.in.IsFilerFavoritesProduct {
		in = in.InnerJoin(dao.StoreFavoritesProduct.Table(), "fp",
			fmt.Sprintf("fp.product_id = pt.product_id and fp.store_id = %d", service.BizCtx().GetStoreId(ctx)),
		)
	}
	return t.buildSearchModel(ctx, in)
}

// buildSearchModel 构建搜索条件
func (t *BuyerSpuListLogic) buildSearchModel(ctx context.Context, in *gdb.Model) *gdb.Model {
	search := t.in.Search
	if g.IsEmpty(search) {
		return in
	}

	q := &do.ProductGroupListInput{
		BaseList: ml.BaseList{
			WhereLike: []*ml.WhereExt{
				{Column: dao.ProductGroup.Columns().GroupName, Val: "%" + search + "%", Symbol: ml.LIKE},
			},
		},
	}
	groupIds := make([]int64, 0, 10)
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
	m := g.Model().Builder().WhereOr(
		g.Model().Builder().WhereLike("pt."+dao.ProductIndex.Columns().ProductName, "%"+search+"%"),
	).WhereOr(
		g.Model().Builder().WhereLike("pt."+dao.ProductIndex.Columns().ProductNameIndex, "%"+search+"%"),
	)

	if len(groupIds) > 0 {
		in = in.LeftJoin(dao.ProductSpuGroup.Table(), "sg3", "sg3.product_id = pt.product_id")
		m = m.WhereOr(
			g.Model().Builder().WhereIn("sg3."+dao.ProductSpuGroup.Columns().GroupId, groupIds),
		)
	}
	in = in.Where(m)
	return in
}

// buildSearchQuery 构建搜索条件
func (t *BuyerSpuListLogic) buildSearchQuery(ctx context.Context, query *do.ProductIndexListInput, search, prefix string) {
	if search == "" {
		return
	}
	itemName := dao.ProductIndex.Columns().ProductName
	categoryId := dao.ProductIndex.Columns().CategoryId
	groupId := dao.ProductIndex.Columns().GroupId
	if prefix != "" {
		itemName = prefix + dao.ProductIndex.Columns().ProductName
		categoryId = prefix + dao.ProductIndex.Columns().CategoryId
		groupId = prefix + dao.ProductIndex.Columns().GroupId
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
func (t *BuyerSpuListLogic) buildCommonQuery(ctx context.Context, query *do.ProductIndexListInput, prefix string) {
	if !g.IsEmpty(t.in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductIndex.Columns().SaleAt,
			Val:    t.in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(t.in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductIndex.Columns().SaleAt,
			Val:    t.in.EndTime,
			Symbol: ml.LT,
		})
	}
	if t.in.StoreId != 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductIndex.Columns().StoreId,
			Val:    t.in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if len(t.in.CategoryId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductIndex.Columns().CategoryId,
			Val:    t.in.CategoryId,
			Symbol: ml.IN,
		})
	}

	if len(t.in.ProductId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: prefix + dao.ProductIndex.Columns().ProductId,
			Val:    t.in.ProductId,
			Symbol: ml.IN,
		})
	}
	// 新的商品分组过滤条件
	if len(t.in.GroupId) > 0 {
		leafGroup, _ := service.ProductGroup().GetGroupLeafsForBuyer(ctx, &model.GroupTreeInputForBuyer{
			StoreId: t.in.StoreId,
			GroupId: int64(t.in.GroupId[0]),
		})
		*leafGroup = append(*leafGroup, int64(t.in.GroupId[0]))
		groupList, errTag := dao.ProductSpuGroup.Find(ctx, &do.ProductSpuGroupListInput{
			Where: do.ProductSpuGroup{
				//GroupId: t.in.GroupId,
				GroupId: *leafGroup,
			},
		})
		if errTag == nil {
			productIds := gdb.ListItemValuesUnique(groupList, "ProductId")
			if productIds == nil || len(productIds) == 0 {
				productIds = append(productIds, -1)
			}
			query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
				Column: prefix + dao.ProductIndex.Columns().ProductId,
				Val:    productIds,
				Symbol: ml.IN,
			})
		}
	}
	// 商城商品分组过滤条件
	if len(t.in.MallGroupId) > 0 {
		leafGroup, _ := service.ProductGroup().GetGroupLeafsForBuyer(ctx, &model.GroupTreeInputForBuyer{
			Scope:   "ALL", //内置分组，和所有供应商分组
			GroupId: int64(t.in.MallGroupId[0]),
		})
		*leafGroup = append(*leafGroup, int64(t.in.MallGroupId[0]))
		groupList, errTag := dao.ProductSpuGroup.Find(ctx, &do.ProductSpuGroupListInput{
			Where: do.ProductSpuGroup{
				GroupId: *leafGroup,
			},
		})
		if errTag == nil {
			productIds := gdb.ListItemValuesUnique(groupList, "ProductId")
			if productIds == nil || len(productIds) == 0 {
				productIds = append(productIds, -1)
			}
			query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
				Column: prefix + dao.ProductIndex.Columns().ProductId,
				Val:    productIds,
				Symbol: ml.IN,
			})
		}
	}
	// 新的商品标签过滤条件
	if len(t.in.TagId) > 0 {
		tagList, errTag := dao.ProductBindTag.Find(ctx, &do.ProductBindTagListInput{
			Where: do.ProductBindTag{
				TagId: t.in.TagId,
			},
		})
		if errTag == nil {
			productIds := gdb.ListItemValuesUnique(tagList, "ProductId")
			if productIds == nil || len(productIds) == 0 {
				productIds = append(productIds, -1)
			}
			query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
				Column: prefix + dao.ProductIndex.Columns().ProductId,
				Val:    productIds,
				Symbol: ml.IN,
			})
		}
	}

	//统一内置，正常上架的，才显示
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: prefix + dao.ProductIndex.Columns().ProductStateId,
		Val:    consts.ProductStateNormal,
		Symbol: ml.EQ,
	})
}
