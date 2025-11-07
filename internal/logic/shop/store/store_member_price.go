package store

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

type sStoreMemberPrice struct{}

func init() {
	service.RegisterStoreMemberPrice(NewStoreMemberPrice())
}

func NewStoreMemberPrice() *sStoreMemberPrice {
	return &sStoreMemberPrice{}
}

func (s *sStoreMemberPrice) Find(ctx context.Context, in *do.StoreMemberPriceListInput) (out []*entity.StoreMemberPrice, err error) {
	out, err = dao.StoreMemberPrice.Find(ctx, in)

	return out, err
}
func (s *sStoreMemberPrice) buildQuery(ctx context.Context, in *model.SellerMemberPriceListInput) (*do.StoreTagListInput, error) {
	query := do.StoreTagListInput{
		BaseList: in.BaseList,
	}
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: "st." + dao.StoreTag.Columns().StoreId,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: "st." + dao.StoreTag.Columns().TagId,
	})
	query.Order = append(query.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: "pi." + dao.ProductItem.Columns().ItemId,
	})
	query.Sidx = ""
	query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
		Column: "st." + dao.StoreTag.Columns().TagState,
		Val:    consts.TagStateEnable,
		Symbol: ml.EQ,
	})
	if !g.IsEmpty(in.StartTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "st." + dao.StoreTag.Columns().CreatedAt,
			Val:    in.StartTime,
			Symbol: ml.GE,
		})
	}
	if !g.IsEmpty(in.EndTime) {
		query.BaseList.WhereExt = append(query.BaseList.WhereExt, &ml.WhereExt{
			Column: "st." + dao.StoreTag.Columns().CreatedAt,
			Val:    in.EndTime,
			Symbol: ml.LT,
		})
	}

	if in.StoreId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "st." + dao.StoreTag.Columns().StoreId,
			Val:    in.StoreId,
			Symbol: ml.EQ,
		})
	}
	if in.TagId > 0 {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "st." + dao.StoreTag.Columns().TagId,
			Val:    in.TagId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.Search) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "st." + dao.StoreTag.Columns().TagName,
			Val:    "%" + in.Search + "%",
			Symbol: ml.LIKE,
		})
	}
	if !g.IsEmpty(in.ProductId) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "pi." + dao.ProductItem.Columns().ProductId,
			Val:    in.ProductId,
			Symbol: ml.EQ,
		})
	}
	if !g.IsEmpty(in.ItemId) {
		query.WhereExt = append(query.WhereExt, &ml.WhereExt{
			Column: "pi." + dao.ProductItem.Columns().ItemId,
			Val:    in.ItemId,
			Symbol: ml.IN,
		})
	}
	return &query, nil
}

func (s *sStoreMemberPrice) listByTagForSeller(ctx context.Context, in *do.StoreTagListInput) (out *model.SellerMemberPriceListOutput, err error) {
	query := dao.StoreTag.Ctx(ctx).As("st").
		LeftJoin(dao.ProductItem.Table(), "pi", "st.store_id = pi.store_id").
		LeftJoin(dao.ProductItemUnit.Table(), "piu", "pi.item_id = piu.item_id").
		LeftJoin(dao.StoreMemberPrice.Table(), "sm", "st.tag_id = sm.tag_id and sm.item_id = pi.item_id and sm.unit_id = piu.unit_id").
		Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.SellerMemberPriceListOutput{
		Items: make([]*model.SellerMemberPriceVo, 0),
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
	query = query.Fields("st.*,pi.product_id,pi.item_id,pi.item_name,pi.item_image,pi.item_cost_price,pi.item_unit_price,sm.member_price,piu.unit_id").
		Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
func (s *sStoreMemberPrice) GetListByTagForSeller(ctx context.Context, in *model.SellerMemberPriceListInput) (*model.SellerMemberPriceListOutput, error) {
	query, errQuery := s.buildQuery(ctx, in)
	if errQuery != nil {
		return nil, errQuery
	}
	out, err := s.listByTagForSeller(ctx, query)
	if err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return out, nil
	}

	itemIds := make([]uint64, 0, len(out.Items))
	unitIds := make([]int64, 0, len(out.Items))
	for _, v := range out.Items {
		itemIds = append(itemIds, uint64(v.ItemId))
		unitIds = append(unitIds, v.UnitId)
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
		if specVo, ok := specVoMap[uint64(out.Items[i].ItemId)]; ok {
			out.Items[i].SkuSpec = specVo
		}
		if units, ok := itemUnitMap[uint64(out.Items[i].ItemId)]; ok {
			for k := range units {
				if units[k].UnitId == out.Items[i].UnitId {
					out.Items[i].ItemUnit = units[k]
				}
			}
		}
	}
	return out, nil
}

func (s *sStoreMemberPrice) getOldMp(ctx context.Context, storeId uint) (map[string]*entity.StoreMemberPrice, error) {
	res, err := s.Find(ctx, &do.StoreMemberPriceListInput{
		Where: do.StoreMemberPrice{
			StoreId: storeId,
		},
	})
	if err != nil {
		return nil, err
	}
	out := make(map[string]*entity.StoreMemberPrice, 10)
	for _, v := range res {
		key := fmt.Sprintf("%d-%d-%d", v.ItemId, v.TagId, v.UnitId)
		out[key] = v
	}
	return out, nil
}

// checkSkuBelongToStoreId 检查商品是否属于店铺
func (s *sStoreMemberPrice) checkSkuBelongToStoreId(ctx context.Context, storeId uint, in []*model.MemberPriceSave) error {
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
func (s *sStoreMemberPrice) SaveForSeller(ctx context.Context, in []*model.MemberPriceSave) error {
	if len(in) == 0 {
		return nil
	}
	if err := s.dealAddForSellerParams(ctx, in); err != nil {
		return err
	}
	mp := make(map[uint][]*model.MemberPriceSave, 10)
	for _, v := range in {
		if v.MemberPrice < 0 {
			return gerror.NewCode(gcode.CodeValidationFailed, "会员价不能小于0")
		}
		if _, ok := mp[v.StoreId]; !ok {
			mp[v.StoreId] = make([]*model.MemberPriceSave, 0)
		}
		mp[v.StoreId] = append(mp[v.StoreId], v)
	}

	for storeId, items := range mp {
		if err := s.checkSkuBelongToStoreId(ctx, storeId, items); err != nil {
			return err
		}
	}
	errTX := dao.StoreMemberPrice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		del := make([]*model.MemberPriceKey, 0, 10)
		for storeId, items := range mp {

			oldMp, errOld := s.getOldMp(ctx, storeId)
			if errOld != nil {
				return errOld
			}

			data := make([]*do.StoreMemberPrice, 0, len(items))
			for _, v := range items {
				key := fmt.Sprintf("%d-%d-%d", v.ItemId, v.TagId, v.UnitId)
				if old, ok := oldMp[key]; ok {
					if v.MemberPrice == 0 {
						del = append(del, &model.MemberPriceKey{
							ItemId:  v.ItemId,
							TagId:   v.TagId,
							StoreId: v.StoreId,
							UnitId:  v.UnitId,
						})
					} else {
						data = append(data, &do.StoreMemberPrice{
							Id:          old.Id,
							StoreId:     v.StoreId,
							TagId:       v.TagId,
							ItemId:      v.ItemId,
							UnitId:      v.UnitId,
							ProductId:   v.ProductId,
							MemberPrice: v.MemberPrice,
						})
					}
				} else {
					if v.MemberPrice == 0 {
						continue
					}
					data = append(data, &do.StoreMemberPrice{
						StoreId:     v.StoreId,
						TagId:       v.TagId,
						ItemId:      v.ItemId,
						UnitId:      v.UnitId,
						ProductId:   v.ProductId,
						MemberPrice: v.MemberPrice,
					})
				}
			}
			if len(data) > 0 {
				_, err := dao.StoreMemberPrice.Saves(ctx, data)
				if err != nil {
					return err
				}
			}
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

// dealAddForSellerParams 处理添加参数
func (s *sStoreMemberPrice) dealAddForSellerParams(ctx context.Context, in []*model.MemberPriceSave) error {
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
func (s *sStoreMemberPrice) RemoveForSeller(ctx context.Context, id []*model.MemberPriceKey) error {
	errTX := dao.StoreMemberPrice.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, v := range id {
			q := &do.StoreMemberPriceListInput{
				Where: do.StoreMemberPrice{
					StoreId: v.StoreId,
					TagId:   v.TagId,
					ItemId:  v.ItemId,
					UnitId:  v.UnitId,
				},
			}
			_, err := dao.StoreMemberPrice.RemoveWhere(ctx, q)
			if err != nil {
				return err
			}
		}

		return nil
	})
	return errTX
}

// DealSkusForBuyer 如果存在有效会员价，则批量返回售卖价格返回会员价
func (s *sStoreMemberPrice) DealSkusForBuyer(ctx context.Context, in []*entity.ProductItem) error {
	for i := range in {
		affected, _ := s.DealSkuForBuyer(ctx, in[i])
		affected += affected
	}
	return nil
}

// DealSkuForBuyer 如果存在有效会员价，则售卖价格返回会员价
func (s *sStoreMemberPrice) DealSkuForBuyer(ctx context.Context, in *entity.ProductItem) (affected int64, err error) {
	inMember := do.StoreMemberPriceListInput{
		Where: do.StoreMemberPrice{
			StoreId:   in.StoreId,
			ItemId:    in.ItemId,
			ProductId: in.ProductId,
		},
	}

	out, _ := s.Find(ctx, &inMember)

	if out != nil {
		//存在有效会员价
		in.ItemSalePrice = out[0].MemberPrice
		//in.SalePriceFromType = consts.SalePriceFromTypeMember
		//nil和1表示存在会员价
		return 1, nil
	}

	return 0, nil
}

// InjectForStoreOrder 为店铺的订单商品注入会员价
func (s *sStoreMemberPrice) InjectForStoreOrder(ctx context.Context, in map[uint]*model.StoreItemForOrderVo) error {
	if len(in) == 0 {
		return nil
	}
	storeIds := make([]uint, 0, len(in))
	for storeId := range in {
		storeIds = append(storeIds, storeId)
	}

	for storeId := range in {
		for i := range in[storeId].Items {
			affected, _ := s.DealSkuForBuyer(ctx, &in[storeId].Items[i].ProductItem)
			affected += affected
		}
	}
	return nil
}
