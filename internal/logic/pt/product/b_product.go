package product

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"sort"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sBuyerProduct struct{}

func init() {
	service.RegisterBuyerProduct(NewBuyerProduct())
}

func NewBuyerProduct() *sBuyerProduct {
	return &sBuyerProduct{}
}

// GetSpuList 商品搜索查询列表
func (s *sBuyerProduct) GetSpuList(ctx context.Context, in *model.BuyerSpuListInput) (out *model.BuyerSpuListOutput, err error) {
	return NewBuyerSpuListLogic(in).GetSpuList(ctx)
}

// GetSpuDetail 读取商品信息
func (s *sBuyerProduct) GetSpuDetail(ctx context.Context, pid any) (detail *model.BuyerSpuDetailOutput, err error) {
	detail = &model.BuyerSpuDetailOutput{
		ProductIndex:  &model.BuyerProductIndexVo{},
		ProductDetail: "",
		Skus:          make([]*model.BuyerSkuDetailVo, 0, 10),
		ReleaseScope:  make([]*model.ProductReleaseScopeVo, 0),
		ScopeOpt:      "ALL",
		IsMyFavorites: false,
	}

	//索引表
	productIndex, errProductIndex := dao.ProductIndex.FindOne(ctx, &do.ProductIndexListInput{Where: do.ProductIndex{
		ProductId: pid,
		//StoreId:   storeId,
	}})
	if errProductIndex != nil {
		return detail, errProductIndex
	}
	if productIndex == nil {
		return detail, nil
	}
	if errScan := gconv.Scan(productIndex, &detail.ProductIndex); errScan != nil {
		return detail, errScan
	}

	//信息表
	productInfo, errProductInfo := dao.ProductInfo.Get(ctx, pid)
	if errProductInfo != nil {
		return detail, errProductInfo
	}
	detail.ProductDetail = productInfo.ProductDetail

	//是否被“我”收藏
	input := model.StoreFavoritesProductListInput{
		Where: do.StoreFavoritesProduct{
			StoreId:   service.BizCtx().GetStoreId(ctx),
			ProductId: pid,
		},
	}
	var favoritesProduct, errFavoritesProduct = service.StoreFavoritesProduct().List(ctx, &input)
	if errFavoritesProduct != nil {
		return detail, errFavoritesProduct
	}
	if len(favoritesProduct.ProductList) > 0 {
		detail.IsMyFavorites = true
	}

	if err := s.injectSkuDetailVoList(ctx, detail); err != nil {
		return detail, err
	}

	// 添加商品评论信息
	if errComment := s.injectComment(ctx, detail); errComment != nil {
		return detail, errComment
	}

	scope, errGetReleaseScope := s.GetReleaseScope(ctx, pid)
	if errGetReleaseScope != nil {
		return detail, errGetReleaseScope
	}
	detail.ReleaseScope = scope
	if len(scope) > 0 {
		detail.ScopeOpt = model.ScopeOptEnum(scope[0].ScopeOpt)
	}

	return detail, nil
}

// GetSkuDetail 读取商品信息
func (s *sBuyerProduct) injectSkuDetailVoList(ctx context.Context, in *model.BuyerSpuDetailOutput) error {
	//SKU表
	q := &do.ProductItemListInput{
		Where: do.ProductItem{
			ProductId: in.ProductIndex.ProductId,
		},
	}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.ProductItem.Columns().ItemEnable,
		Val:    consts.ProductStateNormal,
		Symbol: ml.EQ,
	})
	productItems, errProductItem := dao.ProductItem.Find(ctx, q)
	if errProductItem != nil {
		return errProductItem
	}
	if len(productItems) == 0 {
		return nil
	}

	itemIds := make([]uint64, 0, len(productItems))
	for _, item := range productItems {
		itemIds = append(itemIds, item.ItemId)
	}

	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMapForBuyer(ctx, itemIds)
	if errProductUnit != nil {
		return errProductUnit
	}

	specMp, errGetSkuSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errGetSkuSpecVoMap != nil {
		return errGetSkuSpecVoMap
	}
	for _, item := range productItems {
		vo := &model.BuyerSkuDetailVo{
			ProductItem: *item,
		}
		if !g.IsEmpty(item.MinorInfo) {
			if err := gconv.Scan(item.MinorInfo, &vo.MinorInfoVo); err != nil {
				return err
			}
		}
		if unit, ok := productUnits[item.ItemId]; ok {
			vo.ItemUnit = unit
		}
		if spec, ok := specMp[item.ItemId]; ok {
			vo.SkuSpec = spec
		}
		in.Skus = append(in.Skus, vo)
	}

	return nil
}

// injectComment 添加商品评论信息(SPU级)
func (s *sBuyerProduct) injectComment(ctx context.Context, out *model.BuyerSpuDetailOutput) error {
	out.LastComments = make([]*entity.ProductComment, 0)
	// 商品评论
	commentInput := &model.ProductCommentListInput{
		Where: do.ProductComment{
			ProductId:     out.ProductIndex.ProductId,
			CommentEnable: 1,
		},
	}
	commentInput.Sidx = dao.ProductComment.Columns().CommentTime
	commentInput.Sort = ml.ORDER_BY_DESC
	commentInput.Size = consts.TOP5

	productCommentList, err := service.ProductComment().List(ctx, commentInput)
	if err != nil {
		return err
	}
	if len(productCommentList.Items) == 0 {
		return nil
	}

	out.LastComments = productCommentList.Items
	out.CommentNum = productCommentList.Records

	return nil
}

// GetReleaseScope 获取发布范围
func (s *sBuyerProduct) GetReleaseScope(ctx context.Context, id any) ([]*model.ProductReleaseScopeVo, error) {
	scopes, err := dao.ProductReleaseScope.Find(ctx, &do.ProductReleaseScopeListInput{
		Where: do.ProductReleaseScope{
			ProductId: id,
		},
	})
	if err != nil {
		return nil, err
	}
	if len(scopes) == 0 {
		return nil, nil
	}
	out := make([]*model.ProductReleaseScopeVo, 0, len(scopes))

	scopeTag := make([]int64, 0, len(scopes))
	scopeStore := make([]uint, 0, len(scopes))
	for _, v := range scopes {
		if model.ScopeObjEnum(v.ScopeObj) == consts.ScopeObjTag {
			scopeTag = append(scopeTag, v.ScopeVal)
		} else if model.ScopeObjEnum(v.ScopeObj) == consts.ScopeObjStore {
			scopeStore = append(scopeStore, gconv.Uint(v.ScopeVal))
		}
	}
	tags, errStoreTag := service.StoreTag().Find(ctx, &do.StoreTagListInput{
		Where: do.StoreTag{
			TagId:    scopeTag,
			TagState: consts.TagStateEnable,
		},
	})
	if errStoreTag != nil {
		return nil, errStoreTag
	}
	tagMp := make(map[int64]*entity.StoreTag, len(tags))
	for _, v := range tags {
		tagMp[v.TagId] = v
	}

	storeMp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, scopeStore)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	for _, v := range scopes {
		vo := &model.ProductReleaseScopeVo{
			ProductReleaseScope: *v,
		}

		if model.ScopeObjEnum(v.ScopeObj) == consts.ScopeObjTag {
			if tag, ok := tagMp[v.ScopeVal]; ok {
				vo.ScopeTag = tag
				out = append(out, vo)
			}
		} else if model.ScopeObjEnum(v.ScopeObj) == consts.ScopeObjStore {
			if store, ok := storeMp[gconv.Uint(v.ScopeVal)]; ok {
				vo.ScopeStore = store
				out = append(out, vo)
			}
		}
	}

	return out, nil
}

// GetListByBuyer 同行视角
func (s *sBuyerProduct) GetListByBuyer(ctx context.Context, in *model.BuyerProductBuyerListInput) (out *model.BuyerProductBuyerListOutput, err error) {
	return NewBuyerPtListByBuyerLogic(in).Do(ctx)
}

// GetListBySeller 供应商视角
func (s *sBuyerProduct) GetListBySeller(ctx context.Context, in *model.BuyerProductSellerListInput) (out *model.BuyerProductSellerListOutput, err error) {
	return NewBuyerPtListBySellerLogic(in).Do(ctx)
}

// SearchSuggestion 商品搜索建议
func (s *sBuyerProduct) SearchSuggestion(ctx context.Context, in *model.SearchSuggestionInput) (out []*model.SearchSuggestion, err error) {

	return NewSearchSuggestionLogic(in).Do(ctx)
}

type (
	BuyerPtListByBuyerLogic struct {
		in *model.BuyerProductBuyerListInput
	}
	BuyerPtListBySellerLogic struct {
		in *model.BuyerProductSellerListInput
	}

	SearchSuggestionLogic struct {
		in *model.SearchSuggestionInput
	}
)

func NewBuyerPtListByBuyerLogic(in *model.BuyerProductBuyerListInput) *BuyerPtListByBuyerLogic {
	return &BuyerPtListByBuyerLogic{in: in}
}

func (t *BuyerPtListByBuyerLogic) Do(ctx context.Context) (out *model.BuyerProductBuyerListOutput, err error) {
	out = &model.BuyerProductBuyerListOutput{
		Items: make([]*model.BuyerProductBuyerListVo, 0),
	}
	query := &model.StoreBaseListInput{
		BaseList: t.in.BaseList,
	}

	query.BaseList.Sidx = ""
	if t.in.Search != "" {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + t.in.Search + "%",
			Symbol: ml.LIKE,
		})
	}

	if !g.IsEmpty(t.in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderItem.Columns().CreatedAt,
			Val:    t.in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(t.in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderItem.Columns().CreatedAt,
			Val:    t.in.EndTime,
			Symbol: ml.LT,
		})
	}
	// 获取推荐的采购商
	recommendedPurchaserId, errStoreFavorites := service.StoreFavorites().FindRecommendedBuyerStoreId(ctx, service.BizCtx().GetStoreId(ctx))
	if errStoreFavorites != nil {
		return nil, errStoreFavorites
	}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "oi." + dao.OrderItem.Columns().BuyerStoreId,
		Val:    recommendedPurchaserId,
		Symbol: ml.IN,
	})

	storeList, errStoreBase := dao.StoreBase.ListBuyerStore(ctx, query)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	if errScan := gconv.Scan(storeList, &out); errScan != nil {
		return nil, errScan
	}
	if errInject := t.injectSellerTrade(ctx, out); errInject != nil {
		return nil, errInject
	}

	if errInject := t.injectFavorites(ctx, out); errInject != nil {
		return nil, errInject
	}

	return out, nil
}

// injectSellerTrade 注入供应商交易信息
func (t *BuyerPtListByBuyerLogic) injectSellerTrade(ctx context.Context, in *model.BuyerProductBuyerListOutput) error {
	buyerStoreIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		buyerStoreIds = append(buyerStoreIds, in.Items[i].StoreId)
	}
	query := &do.OrderItemListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.OrderItem.Columns().BuyerStoreId, Val: buyerStoreIds, Symbol: ml.IN},
			},
		},
	}
	service.StoreCustomer().InjectSellerStoreIdsOfBuyerFromCtx(
		ctx,
		&query.BaseList.WhereExt,
		dao.OrderItem.Columns().StoreId,
	)
	// 统计交易次数
	stat, errStat := dao.OrderItem.StatOrderTradeCount(ctx, query)
	if errStat != nil {
		return errStat
	}
	// 获取店铺信息
	storeIds := make([]uint, 0, len(stat))
	for i := range stat {
		storeIds = append(storeIds, stat[i].StoreId)
	}
	storeIds = append(storeIds, buyerStoreIds...)
	storeBaseMp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}
	// 组装数据
	statMp := make(map[uint][]*model.StoreBaseTradeVo, len(stat))
	for i := range stat {
		if _, ok := statMp[stat[i].BuyerStoreId]; !ok {
			statMp[stat[i].BuyerStoreId] = make([]*model.StoreBaseTradeVo, 0)
		}
		if len(statMp[stat[i].BuyerStoreId]) >= 3 {
			continue
		}
		if _, ok := storeBaseMp[stat[i].StoreId]; ok {
			vo := &model.StoreBaseTradeVo{
				TradeNum: stat[i].TradeNum,
			}
			if _, ok2 := storeBaseMp[stat[i].StoreId]; ok2 {
				vo.StoreBaseVo = *storeBaseMp[stat[i].StoreId]
			}
			statMp[stat[i].BuyerStoreId] = append(statMp[stat[i].BuyerStoreId], vo)
		}
	}
	for i := range in.Items {
		if _, ok := statMp[in.Items[i].StoreId]; ok {
			in.Items[i].Top = statMp[in.Items[i].StoreId]
		}
		if _, ok2 := storeBaseMp[in.Items[i].StoreId]; ok2 {
			in.Items[i].StoreBaseVo = *storeBaseMp[in.Items[i].StoreId]
		}
	}
	return nil
}

// injectFavorites 是否被关注
func (t *BuyerPtListByBuyerLogic) injectFavorites(ctx context.Context, in *model.BuyerProductBuyerListOutput) error {
	if service.BizCtx().GetStoreId(ctx) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		storeIds = append(storeIds, in.Items[i].StoreId)
	}
	// 统计交易次数
	mp, errStat := service.StoreFavorites().CheckIsFollowed(ctx, storeIds, service.BizCtx().GetStoreId(ctx))
	if errStat != nil {
		return errStat
	}

	for i := range in.Items {
		if _, ok := mp[in.Items[i].StoreId]; ok {
			in.Items[i].IsFollowed = mp[in.Items[i].StoreId]
		}
	}
	return nil
}

func NewBuyerPtListBySellerLogic(in *model.BuyerProductSellerListInput) *BuyerPtListBySellerLogic {
	return &BuyerPtListBySellerLogic{in: in}
}

func (t *BuyerPtListBySellerLogic) Do(ctx context.Context) (out *model.BuyerProductSellerListOutput, err error) {
	out = &model.BuyerProductSellerListOutput{
		Items: make([]*model.BuyerProductSellerListVo, 0),
	}
	query := &model.StoreBaseListInput{
		BaseList: t.in.BaseList,
	}

	query.BaseList.Sidx = ""
	if t.in.Search != "" {
		query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
			Column: "sb." + dao.StoreBase.Columns().StoreName,
			Val:    "%" + t.in.Search + "%",
			Symbol: ml.LIKE,
		})
	}

	if !g.IsEmpty(t.in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderItem.Columns().CreatedAt,
			Val:    t.in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(t.in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "oi." + dao.OrderItem.Columns().CreatedAt,
			Val:    t.in.EndTime,
			Symbol: ml.LT,
		})
	}
	service.StoreCustomer().InjectSellerStoreIdsOfBuyerFromCtx(
		ctx,
		&query.BaseList.WhereExt,
		"oi."+dao.OrderItem.Columns().StoreId,
	)

	storeList, errStoreBase := dao.StoreBase.ListSellerStore(ctx, query)
	if errStoreBase != nil {
		return nil, errStoreBase
	}
	if errScan := gconv.Scan(storeList, &out); errScan != nil {
		return nil, errScan
	}
	if errInject := t.injectBuyerTrade(ctx, out); errInject != nil {
		return nil, errInject
	}

	if errInject := t.injectFavorites(ctx, out); errInject != nil {
		return nil, errInject
	}

	return out, nil
}

// injectSellerTrade 注入供应商交易信息
func (t *BuyerPtListBySellerLogic) injectBuyerTrade(ctx context.Context, in *model.BuyerProductSellerListOutput) error {
	sellerStoreIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		sellerStoreIds = append(sellerStoreIds, in.Items[i].StoreId)
	}
	// 获取推荐的采购商
	recommendedPurchaserId, errStoreFavorites := service.StoreFavorites().FindRecommendedBuyerStoreId(ctx, service.BizCtx().GetStoreId(ctx))
	if errStoreFavorites != nil {
		return errStoreFavorites
	}
	query := &do.OrderItemListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.OrderItem.Columns().StoreId, Val: sellerStoreIds, Symbol: ml.IN},
			},
		},
	}
	if len(recommendedPurchaserId) > 0 {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: dao.OrderItem.Columns().BuyerStoreId,
			Val:    recommendedPurchaserId,
			Symbol: ml.IN,
		})
	}

	// 统计交易次数
	stat, errStat := dao.OrderItem.StatOrderTradeCount(ctx, query)
	if errStat != nil {
		return errStat
	}
	// 获取店铺信息
	storeIds := make([]uint, 0, len(stat))
	for i := range stat {
		storeIds = append(storeIds, stat[i].StoreId)
		storeIds = append(storeIds, stat[i].BuyerStoreId)
	}
	storeIds = append(storeIds, sellerStoreIds...)
	storeBaseMp, errStoreBase := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if errStoreBase != nil {
		return errStoreBase
	}
	// 组装数据
	statMp := make(map[uint][]*model.StoreBaseTradeVo, len(stat))
	for i := range stat {
		if _, ok := statMp[stat[i].StoreId]; !ok {
			statMp[stat[i].StoreId] = make([]*model.StoreBaseTradeVo, 0)
		}
		if len(statMp[stat[i].StoreId]) >= 3 {
			continue
		}
		if _, ok := storeBaseMp[stat[i].BuyerStoreId]; ok {
			vo := &model.StoreBaseTradeVo{
				TradeNum: stat[i].TradeNum,
			}
			if _, ok2 := storeBaseMp[stat[i].BuyerStoreId]; ok2 {
				vo.StoreBaseVo = *storeBaseMp[stat[i].BuyerStoreId]
			}
			statMp[stat[i].StoreId] = append(statMp[stat[i].StoreId], vo)
		}
	}
	for i := range in.Items {
		if _, ok := statMp[in.Items[i].StoreId]; ok {
			in.Items[i].Top = statMp[in.Items[i].StoreId]
		}
		if _, ok2 := storeBaseMp[in.Items[i].StoreId]; ok2 {
			in.Items[i].StoreBaseVo = *storeBaseMp[in.Items[i].StoreId]
		}
	}
	return nil
}

// injectFavorites 是否被关注
func (t *BuyerPtListBySellerLogic) injectFavorites(ctx context.Context, in *model.BuyerProductSellerListOutput) error {
	if service.BizCtx().GetStoreId(ctx) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(in.Items))
	for i := range in.Items {
		storeIds = append(storeIds, in.Items[i].StoreId)
	}
	// 统计交易次数
	mp, errStat := service.StoreFavorites().CheckIsFollowed(ctx, storeIds, service.BizCtx().GetStoreId(ctx))
	if errStat != nil {
		return errStat
	}

	for i := range in.Items {
		if _, ok := mp[in.Items[i].StoreId]; ok {
			in.Items[i].IsFollowed = mp[in.Items[i].StoreId]
		}
	}
	return nil
}

func NewSearchSuggestionLogic(in *model.SearchSuggestionInput) *SearchSuggestionLogic {
	return &SearchSuggestionLogic{in: in}
}

func (t *SearchSuggestionLogic) Do(ctx context.Context) (out []*model.SearchSuggestion, err error) {
	if t.in.Type == "product" {
		return t.doForProduct(ctx)
	} else if t.in.Type == "seller" {
		return t.doForSeller(ctx)
	}
	return out, err
}

func (t *SearchSuggestionLogic) doForSeller(ctx context.Context) (out []*model.SearchSuggestion, err error) {
	mp := make(map[string]*model.SearchSuggestion, 0)

	if err := t.searchStoreByName(ctx, mp); err != nil {
		return nil, err
	}
	out = make([]*model.SearchSuggestion, 0)
	for _, v := range mp {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].HitNum > out[j].HitNum
	})
	return out, err
}

func (t *SearchSuggestionLogic) searchStoreByName(ctx context.Context, in map[string]*model.SearchSuggestion) error {

	query := &model.StoreBaseListInput{
		BaseList: ml.BaseList{},
	}

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreType,
		Val:    consts.StoreTypeSeller,
		Symbol: ml.EQ,
	})
	query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
		Column: dao.StoreBase.Columns().StoreName,
		Val:    "%" + t.in.Search + "%",
		Symbol: ml.LIKE,
	})
	stats, errStat := dao.StoreBase.StatNameNum(ctx, query)
	if errStat != nil {
		return errStat
	}

	for i := range stats {
		v := &model.SearchSuggestion{
			Search:     t.in.Search,
			Suggestion: stats[i].ItemName,
			HitNum:     stats[i].HitNum,
		}
		in[v.Suggestion] = v
	}

	return nil
}

func (t *SearchSuggestionLogic) doForProduct(ctx context.Context) (out []*model.SearchSuggestion, err error) {
	mp := make(map[string]*model.SearchSuggestion, 0)

	if err := t.searchByName(ctx, mp); err != nil {
		return nil, err
	}
	if err := t.searchByCategory(ctx, mp); err != nil {
		return nil, err
	}
	out = make([]*model.SearchSuggestion, 0)
	for _, v := range mp {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].HitNum > out[j].HitNum
	})
	return out, err
}
func (t *SearchSuggestionLogic) searchByName(ctx context.Context, in map[string]*model.SearchSuggestion) error {

	query := &do.ProductItemListInput{
		BaseList: ml.BaseList{},
	}

	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: dao.ProductItem.Columns().ItemEnable,
		Val:    consts.ProductStateNormal,
		Symbol: ml.EQ,
	})
	query.BaseList.WhereLike = append(query.BaseList.WhereLike, &ml.WhereExt{
		Column: dao.ProductItem.Columns().ItemName,
		Val:    "%" + t.in.Search + "%",
		Symbol: ml.LIKE,
	})
	stats, errStat := dao.ProductItem.StatNameNum(ctx, query)
	if errStat != nil {
		return errStat
	}

	for i := range stats {
		v := &model.SearchSuggestion{
			Search:     t.in.Search,
			Suggestion: stats[i].ItemName,
			HitNum:     stats[i].HitNum,
		}
		in[v.Suggestion] = v
	}

	return nil
}

func (t *SearchSuggestionLogic) searchByCategory(ctx context.Context, in map[string]*model.SearchSuggestion) error {

	cate, err := service.ProductCategory().Find(ctx, &do.ProductCategoryListInput{
		BaseList: ml.BaseList{
			WhereLike: []*ml.WhereExt{
				{
					Column: dao.ProductCategory.Columns().CategoryName,
					Val:    "%" + t.in.Search + "%",
					Symbol: ml.LIKE,
				},
			},
		},
	})
	if err != nil {
		g.Log().Error(ctx, err)
	}
	if cate == nil || len(cate) == 0 {
		return nil
	}
	for i := range cate {
		cateIds := make([]uint, 0, len(cate))
		cateIds = append(cateIds, cate[i].CategoryId)
		leaf, errGetCategoryLeafs := service.ProductCategory().GetCategoryLeafs(ctx, cate[i].CategoryId)
		if errGetCategoryLeafs != nil {
			g.Log().Error(ctx, errGetCategoryLeafs)
		}
		if leaf != nil && len(*leaf) > 0 {
			cateIds = append(cateIds, *leaf...)
		}

		query := &do.ProductItemListInput{
			BaseList: ml.BaseList{
				WhereExt: []*ml.WhereExt{
					{Column: dao.ProductItem.Columns().ItemEnable, Val: consts.ProductStateNormal, Symbol: ml.EQ},
					{Column: dao.ProductItem.Columns().CategoryId, Val: cateIds, Symbol: ml.IN},
				},
			},
		}
		stats, errStat := dao.ProductItem.StatNameNum(ctx, query)
		if errStat != nil {
			return errStat
		}
		for k := range stats {
			if _, ok := in[cate[i].CategoryName]; !ok {
				v := &model.SearchSuggestion{
					Search:     t.in.Search,
					Suggestion: cate[i].CategoryName,
					HitNum:     stats[k].HitNum,
				}
				in[cate[i].CategoryName] = v
			} else {
				in[cate[i].CategoryName].HitNum += stats[k].HitNum
			}
		}
	}
	return nil
}
