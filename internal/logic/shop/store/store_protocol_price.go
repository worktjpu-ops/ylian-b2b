package store

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/core/ml"
)

type sStoreProtocolPrice struct{}

func init() {
	service.RegisterStoreProtocolPrice(NewStoreProtocolPrice())
}

func NewStoreProtocolPrice() *sStoreProtocolPrice {
	return &sStoreProtocolPrice{}
}

func (s *sStoreProtocolPrice) Find(ctx context.Context, in *do.StoreProtocolPriceListInput) (out []*entity.StoreProtocolPrice, err error) {
	out, err = dao.StoreProtocolPrice.Find(ctx, in)

	return out, err
}
func (s *sStoreProtocolPrice) buildH5Query(ctx context.Context, in *model.SellerProtocolPriceListInput) (*do.StoreProtocolPriceListInput, error) {
	query := do.StoreProtocolPriceListInput{
		BaseList: in.BaseList,
	}
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: "pp." + dao.StoreProtocolPrice.Columns().BuyerStoreId,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: "pp." + dao.StoreProtocolPrice.Columns().ItemId,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: "pp." + dao.StoreProtocolPrice.Columns().ProductId,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: in.Sort,
		Sidx: "pp." + in.Sidx,
	})
	query.BaseList.Sidx = ""

	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	if in.ProductId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().ProductId,
			Val:    in.ProductId,
			Symbol: ml.EQ,
		})
	}
	if in.StoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if in.BuyerStoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().BuyerStoreId,
			Val:    in.BuyerStoreId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.Search) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
				m := q.Builder()
				m = m.WhereOr(
					q.Builder().WhereLike("sb."+dao.StoreBase.Columns().StoreName, "%"+in.Search+"%"),
				)
				m = m.WhereOr(
					q.Builder().WhereLike("pi."+dao.ProductItem.Columns().ItemName, "%"+in.Search+"%"),
				)
				return q.Where(m)
			}),
			Symbol: ml.FIND_Func,
		})
	}
	return &query, nil
}

func (s *sStoreProtocolPrice) buildH5FindProtocolPriceQuery(ctx context.Context, in *model.SellerProtocolPriceListInput, query *do.StoreProtocolPriceListInput) error {

	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	if in.StoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "pp." + dao.StoreProtocolPrice.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	return nil
}

func (s *sStoreProtocolPrice) listH5PtAtProtocolPrice(
	ctx context.Context,
	in *do.StoreProtocolPriceListInput,
	p *model.SellerProtocolPriceListInput,
) (*model.SellerH5ProtocolPriceListOutput, error) {

	sub := dao.StoreProtocolPrice.Ctx(ctx).As("pp")
	if !g.IsEmpty(p.Search) {
		sub = sub.InnerJoin(dao.StoreBase.Table(), "sb", "sb.store_id = pp.buyer_store_id").
			InnerJoin(dao.ProductItem.Table(), "pi", "pi.item_id = pp.item_id")
	}
	sub = sub.Group("pp.product_id,pp.buyer_store_id,pp.store_id")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out := &model.SellerH5ProtocolPriceListOutput{
		Items: make([]*model.SellerH5ProtocolPriceVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size
	// 查询记录总数
	count, err1 := sub.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub = sub.Fields("pp.product_id,pp.buyer_store_id,pp.store_id,max(pp.updated_at) as updated_at")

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
func (s *sStoreProtocolPrice) findH5ProtocolPrice(ctx context.Context, in *do.StoreProtocolPriceListInput) ([]*model.SellerSkuProtocolPriceVo, error) {
	sub := dao.StoreProtocolPrice.Ctx(ctx).As("pp")

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out := make([]*model.SellerSkuProtocolPriceVo, 0)

	// 排序
	sub = ml.BuildOrder(sub, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			sub = ml.BuildOrder(sub, it.Sidx, it.Sort)
		}
	}

	// 对象转换
	if err := sub.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}
func (s *sStoreProtocolPrice) GetH5ListForSeller(ctx context.Context, in *model.SellerProtocolPriceListInput) (*model.SellerH5ProtocolPriceListOutput, error) {
	query, errQuery := s.buildH5Query(ctx, in)
	if errQuery != nil {
		return nil, errQuery
	}
	out, err := s.listH5PtAtProtocolPrice(ctx, query, in)
	if err != nil {
		return nil, err
	}
	if err := s.injectH5BuyerStoreVo(ctx, out); err != nil {
		return nil, err
	}

	pIds := make([]uint64, 0, len(out.Items))
	for _, v := range out.Items {
		pIds = append(pIds, v.ProductId)
	}
	productIndex, errProductIndex := service.ProductIndex().Find(ctx, &do.ProductIndexListInput{
		Where: do.ProductIndex{
			ProductId: pIds,
		},
	})
	if errProductIndex != nil {
		return nil, errProductIndex
	}

	for i := range out.Items {
		for k := range productIndex {
			if productIndex[k].ProductId == out.Items[i].ProductId {
				if err := gconv.Scan(productIndex[k], &out.Items[i].SellerProductIndexVo); err != nil {
					return nil, err
				}
				break
			}
		}
	}

	if err := s.injectSkuProtocolPrice(ctx, in, out); err != nil {
		return nil, err
	}

	return out, nil
}

// injectH5BuyerStoreVo 注入买家店铺信息
func (s *sStoreProtocolPrice) injectH5BuyerStoreVo(ctx context.Context, out *model.SellerH5ProtocolPriceListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))

	for _, v := range out.Items {
		storeIds = append(storeIds, v.BuyerStoreId)
		storeIds = append(storeIds, v.StoreId)
	}
	if len(storeIds) == 0 {
		return nil
	}
	res, err := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if err != nil {
		return err
	}
	for i := range out.Items {
		if buyerStore, ok := res[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].BuyerStore = buyerStore
		}
		if store, ok := res[out.Items[i].StoreId]; ok {
			out.Items[i].SellerStore = store
		}
	}

	return nil
}

// injectH5BuyerStoreVo 注入买家店铺信息
func (s *sStoreProtocolPrice) injectSkuProtocolPrice(
	ctx context.Context,
	in *model.SellerProtocolPriceListInput,
	out *model.SellerH5ProtocolPriceListOutput,
) error {
	pIds := make([]uint64, 0, len(out.Items))
	buyerStoreIds := make([]uint, 0, len(out.Items))
	for _, v := range out.Items {
		pIds = append(pIds, v.ProductId)
		buyerStoreIds = append(buyerStoreIds, v.BuyerStoreId)
	}
	query := &do.StoreProtocolPriceListInput{}
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "pp." + dao.StoreProtocolPrice.Columns().ProductId,
		Val:    array.ArrayUnique(pIds),
		Symbol: ml.IN,
	})
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "pp." + dao.StoreProtocolPrice.Columns().BuyerStoreId,
		Val:    array.ArrayUnique(buyerStoreIds),
		Symbol: ml.IN,
	})
	if err := s.buildH5FindProtocolPriceQuery(ctx, in, query); err != nil {
		return err
	}
	skus, err := s.findH5ProtocolPrice(ctx, query)
	if err != nil {
		return err
	}

	itemIds := make([]uint64, 0, len(out.Items))
	unitIds := make([]int64, 0, len(out.Items))
	for _, v := range skus {
		itemIds = append(itemIds, v.ItemId)
		unitIds = append(unitIds, v.UnitId)
	}
	productItem, errProductItem := service.ProductItem().Find(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId: itemIds,
		},
	})
	if errProductItem != nil {
		return errProductItem
	}
	specVoMap, errGetSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errGetSpecVoMap != nil {
		return errGetSpecVoMap
	}

	itemUnitMap, errProductItemUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if errProductItemUnit != nil {
		return errProductItemUnit
	}

	for i := range skus {
		skus[i].SkuSpec = make([]*model.ISpecVo, 0)
		for k := range productItem {
			if productItem[k].ItemId == skus[i].ItemId {
				if err := gconv.Scan(productItem[k], &skus[i].ProductItem); err != nil {
					return err
				}
				break
			}
		}

		if units, ok := itemUnitMap[skus[i].ItemId]; ok {
			for k := range units {
				if units[k].UnitId == skus[i].UnitId {
					skus[i].ItemUnit = units[k]
				}
			}
		}
		if specVo, ok := specVoMap[skus[i].ItemId]; ok {
			skus[i].SkuSpec = specVo
		}
	}

	ptMp := make(map[string][]*model.SellerSkuProtocolPriceVo, len(skus))
	for i := range skus {
		key := fmt.Sprintf("%v_%v", skus[i].ProductId, skus[i].BuyerStoreId)
		if _, ok := ptMp[key]; !ok {
			ptMp[key] = make([]*model.SellerSkuProtocolPriceVo, 0)
		}
		ptMp[key] = append(ptMp[key], skus[i])
	}
	for i := range out.Items {
		key := fmt.Sprintf("%v_%v", skus[i].ProductId, skus[i].BuyerStoreId)
		if skuList, ok := ptMp[key]; ok {
			out.Items[i].Skus = skuList
		}
	}

	return nil
}
func (s *sStoreProtocolPrice) listPcPtAtProtocolPrice(
	ctx context.Context,
	in *do.StoreProtocolPriceListInput,
	p *model.SellerProtocolPriceListInput,
) (*model.SellerPcProtocolPriceListOutput, error) {

	sub := dao.StoreProtocolPrice.Ctx(ctx).As("pp")
	if !g.IsEmpty(p.Search) {
		sub = sub.InnerJoin(dao.StoreBase.Table(), "sb", "sb.store_id = pp.buyer_store_id").
			InnerJoin(dao.ProductItem.Table(), "pi", "pi.item_id = pp.item_id")
	}

	sub = ml.BuildWhere(sub, in.WhereLike, in.WhereExt)

	out := &model.SellerPcProtocolPriceListOutput{
		Items: make([]*model.SellerPcProtocolPriceVo, 0),
	}
	out.Page = in.Page
	out.Size = in.Size
	// 查询记录总数
	count, err1 := sub.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	sub = sub.Fields("pp.*")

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
func (s *sStoreProtocolPrice) GetPcListForSeller(ctx context.Context, in *model.SellerProtocolPriceListInput) (*model.SellerPcProtocolPriceListOutput, error) {
	query, errQuery := s.buildH5Query(ctx, in)
	if errQuery != nil {
		return nil, errQuery
	}
	out, err := s.listPcPtAtProtocolPrice(ctx, query, in)
	if err != nil {
		return nil, err
	}
	if err := s.injectPcBuyerStoreVo(ctx, out); err != nil {
		return nil, err
	}

	itemIds := make([]uint64, 0, len(out.Items))
	unitIds := make([]int64, 0, len(out.Items))
	for _, v := range out.Items {
		itemIds = append(itemIds, v.ItemId)
		unitIds = append(unitIds, v.UnitId)
	}
	productItem, errProductItem := service.ProductItem().Find(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId: itemIds,
		},
	})
	if errProductItem != nil {
		return nil, errProductItem
	}

	specVoMap, errGetSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errGetSpecVoMap != nil {
		return nil, errGetSpecVoMap
	}

	itemUnitMap, errProductItemUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if errProductItemUnit != nil {
		return nil, errProductItemUnit
	}

	for i := range out.Items {
		out.Items[i].SkuSpec = make([]*model.ISpecVo, 0)
		for k := range productItem {
			if productItem[k].ItemId == out.Items[i].ItemId {
				if err := gconv.Scan(productItem[k], &out.Items[i].ProductItem); err != nil {
					return nil, err
				}
				break
			}
		}

		if specVo, ok := specVoMap[out.Items[i].ItemId]; ok {
			out.Items[i].SkuSpec = specVo
		}

		if units, ok := itemUnitMap[out.Items[i].ItemId]; ok {
			for k := range units {
				if units[k].UnitId == out.Items[i].UnitId {
					out.Items[i].ItemUnit = units[k]
				}
			}
		}
	}

	return out, nil
}

// injectH5BuyerStoreVo 注入买家店铺信息
func (s *sStoreProtocolPrice) injectPcBuyerStoreVo(ctx context.Context, out *model.SellerPcProtocolPriceListOutput) error {
	storeIds := make([]uint, 0, len(out.Items))

	for _, v := range out.Items {
		storeIds = append(storeIds, v.BuyerStoreId)
		storeIds = append(storeIds, v.StoreId)
	}
	if len(storeIds) == 0 {
		return nil
	}
	res, err := service.StoreBase().GetStoreBaseVoMap(ctx, storeIds)
	if err != nil {
		return err
	}
	for i := range out.Items {
		if buyerStore, ok := res[out.Items[i].BuyerStoreId]; ok {
			out.Items[i].BuyerStore = buyerStore
		}
		if store, ok := res[out.Items[i].StoreId]; ok {
			out.Items[i].SellerStore = store
		}
	}

	return nil
}
func (s *sStoreProtocolPrice) addRecord(ctx context.Context, in interface{}) error {
	mp := make(map[uint][]model.ProtocolPriceKey, 10)
	switch v := in.(type) {
	case []*model.ProtocolPriceSave:
		for _, item := range v {
			if _, ok := mp[item.StoreId]; !ok {
				mp[item.StoreId] = make([]model.ProtocolPriceKey, 0)
			}
			mp[item.StoreId] = append(mp[item.StoreId], item.ProtocolPriceKey)
		}
	case []*model.ProtocolPriceKey:
		for _, item := range v {
			if _, ok := mp[item.StoreId]; !ok {
				mp[item.StoreId] = make([]model.ProtocolPriceKey, 0)
			}
			mp[item.StoreId] = append(mp[item.StoreId], *item)
		}
	}
	if len(mp) == 0 {
		return nil
	}

	for _, items := range mp {
		for _, item := range items {
			res, err := s.Find(ctx, &do.StoreProtocolPriceListInput{
				Where: do.StoreProtocolPrice{
					StoreId:      item.StoreId,
					BuyerStoreId: item.BuyerStoreId,
				},
			})
			if err != nil {
				return err
			}
			data := do.StoreProtocolRecord{
				StoreId:      item.StoreId,
				BuyerStoreId: item.BuyerStoreId,
				SellerId:     service.BizCtx().GetUserId(ctx),
				Content:      gconv.String(res),
			}
			if res == nil {
				data.Content = "[]"
			}
			_, err = dao.StoreProtocolRecord.Add(ctx, &data)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *sStoreProtocolPrice) getOldMp(ctx context.Context, storeId uint) (map[string]*entity.StoreProtocolPrice, error) {
	res, err := s.Find(ctx, &do.StoreProtocolPriceListInput{
		Where: do.StoreProtocolPrice{
			StoreId: storeId,
			//ProtocolState: consts.ProtocolStateEnable,
		},
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]*entity.StoreProtocolPrice, 0)
	for _, v := range res {
		key := fmt.Sprintf("%d-%d-%d", v.ItemId, v.BuyerStoreId, v.UnitId)
		out[key] = v
	}
	return out, nil
}

// checkBuyerIsCustomer 检查客户是否存在
func (s *sStoreProtocolPrice) checkBuyerIsCustomer(ctx context.Context, storeId uint, in []*model.ProtocolPriceSave) error {
	if len(in) == 0 {
		return nil
	}
	res, errStoreCustomer := service.StoreCustomer().GetBuyerStoreIdsOfSeller(ctx, storeId)
	if errStoreCustomer != nil {
		return errStoreCustomer
	}
	if len(res) == 0 {
		return gerror.New("客户不存在")
	}
	for _, x := range in {
		isExists := false
		for _, v := range res {
			if v == x.BuyerStoreId {
				isExists = true
				break
			}
		}
		if !isExists {
			return gerror.New("客户不存在")
		}
	}
	return nil
}

// checkSkuBelongToStoreId 检查商品是否属于店铺
func (s *sStoreProtocolPrice) checkSkuBelongToStoreId(ctx context.Context, storeId uint, in []*model.ProtocolPriceSave) error {
	if len(in) == 0 {
		return nil
	}
	itemIds := make([]uint64, 0)
	for _, v := range in {
		itemIds = append(itemIds, v.ItemId)
	}
	res, errStoreCustomer := service.ProductItem().Find(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId:  itemIds,
			StoreId: storeId,
		},
	})
	if errStoreCustomer != nil {
		return errStoreCustomer
	}
	if len(res) == 0 {
		return gerror.New("商品不存在")
	}

	for _, x := range in {
		isExists := false
		for _, v := range res {
			if v.ItemId == x.ItemId {
				isExists = true
			}
		}
		if !isExists {
			return gerror.New("商品不存在")
		}
	}
	return nil
}
func (s *sStoreProtocolPrice) AddForSeller(ctx context.Context, in []*model.ProtocolPriceSave) error {
	if len(in) == 0 {
		return nil
	}
	if err := s.dealAddForSellerParams(ctx, in); err != nil {
		return err
	}
	mp := make(map[uint][]*model.ProtocolPriceSave, 10)
	for _, v := range in {
		if v.ProtocolPrice < 0 {
			return gerror.NewCode(gcode.CodeValidationFailed, "协议价不能小于0")
		}
		if _, ok := mp[v.StoreId]; !ok {
			mp[v.StoreId] = make([]*model.ProtocolPriceSave, 0)
		}
		mp[v.StoreId] = append(mp[v.StoreId], v)
	}

	for storeId, items := range mp {
		if err := s.checkBuyerIsCustomer(ctx, storeId, items); err != nil {
			return err
		}
		if err := s.checkSkuBelongToStoreId(ctx, storeId, items); err != nil {
			return err
		}
	}
	errTX := dao.StoreProtocolPrice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		del := make([]*model.ProtocolPriceKey, 0, 10)
		for storeId, items := range mp {
			//protocolNo := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeProtocolPrice)

			oldMp, errOld := s.getOldMp(ctx, storeId)
			if errOld != nil {
				return errOld
			}

			data := make([]*do.StoreProtocolPrice, 0, len(items))
			for _, v := range items {

				key := fmt.Sprintf("%d-%d-%d", v.ItemId, v.BuyerStoreId, v.UnitId)
				if old, ok := oldMp[key]; ok {
					if v.ProtocolPrice == 0 {
						del = append(del, &model.ProtocolPriceKey{
							ItemId:       v.ItemId,
							BuyerStoreId: v.BuyerStoreId,
							StoreId:      v.StoreId,
							UnitId:       v.UnitId,
						})
					} else {
						data = append(data, &do.StoreProtocolPrice{
							Id:            old.Id,
							StoreId:       v.StoreId,
							BuyerStoreId:  v.BuyerStoreId,
							ItemId:        v.ItemId,
							ProductId:     v.ProductId,
							UnitId:        v.UnitId,
							ProtocolPrice: v.ProtocolPrice,
						})
					}
				} else {
					if v.ProtocolPrice == 0 {
						continue
					}
					data = append(data, &do.StoreProtocolPrice{
						StoreId:       v.StoreId,
						BuyerStoreId:  v.BuyerStoreId,
						ItemId:        v.ItemId,
						UnitId:        v.UnitId,
						ProductId:     v.ProductId,
						ProtocolPrice: v.ProtocolPrice,
					})
				}
			}
			if len(data) > 0 {
				_, err := dao.StoreProtocolPrice.Saves(ctx, data)
				if err != nil {
					return err
				}
			}
		}

		if err := s.addRecord(ctx, in); err != nil {
			return err
		}
		if len(del) > 0 {
			if err := s.RemoveForSeller(ctx, del); err != nil {
				return err
			}
		}
		return nil
	})
	return errTX
}

func (s *sStoreProtocolPrice) EditForSeller(ctx context.Context, in []*model.ProtocolPriceSave) error {
	return s.AddForSeller(ctx, in)
}

// dealAddForSellerParams 处理添加参数
func (s *sStoreProtocolPrice) dealAddForSellerParams(ctx context.Context, in []*model.ProtocolPriceSave) error {
	itemIds := make([]uint64, 0, len(in))
	for _, v := range in {
		itemIds = append(itemIds, v.ItemId)
	}
	list, err := service.ProductItem().Gets(ctx, itemIds)
	if err != nil {
		return err
	}
	for i := range in {
		for k := range list {
			if in[i].ItemId != list[k].ItemId {
				continue
			}
			in[i].ProductId = list[k].ProductId
			break
		}
	}
	return nil
}
func (s *sStoreProtocolPrice) RemoveForSeller(ctx context.Context, id []*model.ProtocolPriceKey) error {
	errTX := dao.StoreProtocolPrice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, v := range id {
			q := &do.StoreProtocolPriceListInput{
				Where: do.StoreProtocolPrice{
					StoreId:      v.StoreId,
					BuyerStoreId: v.BuyerStoreId,
					ItemId:       v.ItemId,
					UnitId:       v.UnitId,
				},
			}
			_, err := dao.StoreProtocolPrice.RemoveWhere(ctx, q)
			if err != nil {
				return err
			}
		}

		if err := s.addRecord(ctx, id); err != nil {
			return err
		}
		return nil
	})
	return errTX
}

type extraPriceInput struct {
	BuyerStoreId []any
	StoreIds     []any
	ItemIds      []any
	ProductIds   []any
	UnitIds      []any
}

type extraPriceOutput struct {
	ProtocolPrice *float64
	MemberPrice   *float64
}

// getExtraPrices 获取额外的价格
func (s *sStoreProtocolPrice) getExtraPrices(ctx context.Context, in *extraPriceInput) (map[string]*extraPriceOutput, error) {
	type StoreMemberPrice struct {
		BuyerStoreId uint `gorm:"buyer_store_id"`
		entity.StoreMemberPrice
	}
	var protocolList []*entity.StoreProtocolPrice
	var memberPrices []*StoreMemberPrice
	extraPrices := make(map[string]*extraPriceOutput)

	p := dao.StoreProtocolPrice.Ctx(ctx).
		Fields(
			dao.StoreProtocolPrice.Columns().StoreId,
			dao.StoreProtocolPrice.Columns().BuyerStoreId,
			dao.StoreProtocolPrice.Columns().ItemId,
			dao.StoreProtocolPrice.Columns().ProductId,
			dao.StoreProtocolPrice.Columns().UnitId,
			dao.StoreProtocolPrice.Columns().ProtocolPrice,
		).
		WhereIn(dao.StoreProtocolPrice.Columns().StoreId, in.StoreIds).
		WhereIn(dao.StoreProtocolPrice.Columns().BuyerStoreId, in.BuyerStoreId).
		WhereIn(dao.StoreProtocolPrice.Columns().ItemId, in.ItemIds).
		WhereIn(dao.StoreProtocolPrice.Columns().ProductId, in.ProductIds)
	//Where(dao.StoreProtocolPrice.Columns().ProtocolState, consts.ProtocolStateEnable).
	if len(in.UnitIds) > 0 {
		p = p.WhereIn(dao.StoreProtocolPrice.Columns().UnitId, in.UnitIds)
	}
	err := p.Scan(&protocolList)
	if err != nil {
		return nil, err
	}
	for _, p := range protocolList {
		key := fmt.Sprintf("%d_%d_%d_%d_%d", p.StoreId, p.BuyerStoreId, p.ItemId, p.ProductId, p.UnitId)
		_, ok := extraPrices[key]
		if !ok {
			extraPrices[key] = &extraPriceOutput{}
		}
		extraPrices[key].ProtocolPrice = &p.ProtocolPrice
	}

	m := dao.StoreMemberPrice.DB().Model(dao.StoreMemberPrice.Table(), "m").Safe().Ctx(ctx).
		Fields(
			fmt.Sprintf("%s as buyer_store_id", dao.StoreCustomerTag.Columns().BuyerStoreId),
			"m.*",
		).
		InnerJoin(dao.StoreCustomerTag.Table(), "t", "m.store_id = t.store_id and m.tag_id = t.tag_id").
		LeftJoin(dao.StoreTag.Table(), "st", "m.tag_id = st.tag_id").
		WhereIn("m.store_id", in.StoreIds).
		WhereIn("t.buyer_store_id", in.BuyerStoreId).
		Where("st.tag_state", consts.TagStateEnable).
		WhereIn(fmt.Sprintf("m.%s", dao.StoreMemberPrice.Columns().ItemId), in.ItemIds).
		WhereIn(fmt.Sprintf("m.%s", dao.StoreMemberPrice.Columns().ProductId), in.ProductIds)

	if len(in.UnitIds) > 0 {
		m = m.WhereIn(fmt.Sprintf("m.%s", dao.StoreMemberPrice.Columns().UnitId), in.UnitIds)
	}
	err = m.Scan(&memberPrices)
	if err != nil {
		return nil, err
	}
	for _, m := range memberPrices {
		key := fmt.Sprintf("%d_%d_%d_%d_%d", m.StoreId, m.BuyerStoreId, m.ItemId, m.ProductId, m.UnitId)
		_, ok := extraPrices[key]
		if !ok {
			extraPrices[key] = &extraPriceOutput{}
		}
		extraPrices[key].MemberPrice = &m.MemberPrice
	}
	return extraPrices, nil
}

func (s *sStoreProtocolPrice) unpackExtraPrices(in map[string]*extraPriceOutput, key string, def float64) (float64, uint) {
	if in != nil {
		if extra, exist := in[key]; exist {
			if extra.ProtocolPrice != nil {
				return *extra.ProtocolPrice, consts.SalePriceFromTypeProtocol
			}
			if extra.MemberPrice != nil {
				return *extra.MemberPrice, consts.SalePriceFromTypeMember
			}
		}
	}
	return def, consts.SalePriceFromTypeDefault
}

// DealSkusForBuyer 如果存在有效协议价，则批量返回售卖价格返回协议价
func (s *sStoreProtocolPrice) DealSkusForBuyer(ctx context.Context, in []*entity.ProductItem) error {
	storeIds := gdb.ListItemValuesUnique(in, "StoreId")
	itemId := gdb.ListItemValuesUnique(in, "ItemId")
	productId := gdb.ListItemValuesUnique(in, "ProductId")
	unitId := gdb.ListItemValuesUnique(in, "UnitId")
	storeId := service.BizCtx().GetStoreId(ctx)
	mapPrices, err := s.getExtraPrices(ctx, &extraPriceInput{
		BuyerStoreId: []any{storeId},
		StoreIds:     storeIds,
		ItemIds:      itemId,
		ProductIds:   productId,
		UnitIds:      unitId,
	})
	if err != nil {
		return err
	}
	for i := range in {
		key := fmt.Sprintf("%d_%d_%d_%d_%d", in[i].StoreId, storeId, in[i].ItemId, in[i].ProductId, in[i].UnitId)
		in[i].ItemSalePrice, in[i].SalePriceFromType = s.unpackExtraPrices(mapPrices, key, in[i].ItemSalePrice)
	}
	return nil
}

// DealSkuForBuyer 如果存在有效协议价，则售卖价格返回协议价
func (s *sStoreProtocolPrice) DealSkuForBuyer(ctx context.Context, in *entity.ProductItem) (affected int64, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)
	mapPrices, err := s.getExtraPrices(ctx, &extraPriceInput{
		BuyerStoreId: []any{storeId},
		StoreIds:     []any{in.StoreId},
		ItemIds:      []any{in.ItemId},
		ProductIds:   []any{in.ProductId},
	})
	if err != nil {
		return 0, err
	}
	key := fmt.Sprintf("%d_%d_%d_%d", in.StoreId, storeId, in.ItemId, in.ProductId)
	in.ItemSalePrice, in.SalePriceFromType = s.unpackExtraPrices(mapPrices, key, in.ItemSalePrice)
	return 0, nil
}

// InjectForStoreOrder 为店铺的订单商品注入协议价或客群价
func (s *sStoreProtocolPrice) InjectForStoreOrder(ctx context.Context, in map[uint]map[int]*model.StoreItemForOrderVo) error {
	if len(in) == 0 {
		return nil
	}
	var storeIds []any
	var itemIds []any
	var productIds []any
	var unitIds []any
	for id, whMp := range in {
		storeIds = append(storeIds, id)

		for _, vo := range whMp {
			for i := range vo.Items {
				itemIds = append(itemIds, vo.Items[i].ItemId)
				productIds = append(productIds, vo.Items[i].ProductId)
				unitIds = append(unitIds, vo.Items[i].UnitId)
			}
		}
	}

	mapPrices, err := s.getExtraPrices(ctx, &extraPriceInput{
		BuyerStoreId: []any{service.BizCtx().GetStoreId(ctx)},
		StoreIds:     storeIds,
		ItemIds:      itemIds,
		ProductIds:   productIds,
		UnitIds:      unitIds,
	})
	if err != nil {
		return err
	}

	for storeId := range in {
		for whId := range in[storeId] {
			for i := range in[storeId][whId].Items {
				key := fmt.Sprintf(
					"%d_%d_%d_%d_%d",
					storeId,
					service.BizCtx().GetStoreId(ctx),
					in[storeId][whId].Items[i].ItemId,
					in[storeId][whId].Items[i].ProductId,
					in[storeId][whId].Items[i].UnitId,
				)
				in[storeId][whId].Items[i].ItemSalePrice, in[storeId][whId].Items[i].SalePriceFromType = s.unpackExtraPrices(mapPrices, key, in[storeId][whId].Items[i].ItemSalePrice)
			}
		}
	}
	return nil
}

// InjectSkuListExtra 为店铺的商品列表注入协议价或客群价
func (s *sStoreProtocolPrice) InjectSkuListExtra(ctx context.Context, out *model.SellerSkuListOutput) error {
	if len(out.Items) == 0 {
		return nil
	}
	var storeIds []any
	var buyerStoreIds []any
	var itemIds []any
	var productIds []any
	for _, v := range out.Items {
		storeIds = append(storeIds, v.StoreId)
		buyerStoreIds = append(buyerStoreIds, v.Extra.BuyerStoreId)
		itemIds = append(itemIds, v.ItemId)
		productIds = append(productIds, v.ProductId)
	}

	mapPrices, err := s.getExtraPrices(ctx, &extraPriceInput{
		BuyerStoreId: buyerStoreIds,
		StoreIds:     storeIds,
		ItemIds:      itemIds,
		ProductIds:   productIds,
	})
	if err != nil {
		return err
	}
	mp := make(map[string]map[string]*extraPriceOutput)
	for k, v := range mapPrices {
		keys := strings.Split(k, "_")
		key := fmt.Sprintf("%v_%v_%v_%v", keys[0], keys[1], keys[2], keys[3])
		if _, ok := mp[key]; !ok {
			mp[key] = make(map[string]*extraPriceOutput)
		}
		mp[key][keys[4]] = v
	}

	for _, v := range out.Items {
		key := fmt.Sprintf("%d_%d_%d_%d", v.StoreId, v.Extra.BuyerStoreId, v.ItemId, v.ProductId)
		if _, ok := mp[key]; ok {
			for unitIdKey := range mp[key] {
				v.Extra.DiscountMap[gvar.New(unitIdKey).Int64()], _ = s.unpackExtraPrices(mp[key], unitIdKey, v.Extra.DiscountMap[gvar.New(unitIdKey).Int64()])
			}
		}
	}

	return nil
}
