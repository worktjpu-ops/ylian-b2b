package product

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type sProductItemUnit struct{}

func init() {
	service.RegisterProductItemUnit(NewProductItemUnit())
}

func NewProductItemUnit() *sProductItemUnit {
	return &sProductItemUnit{}
}

// Get 读取类型
func (s *sProductItemUnit) Get(ctx context.Context, id any) (out *entity.ProductItemUnit, err error) {
	var list []*entity.ProductItemUnit
	list, err = s.Gets(ctx, id)

	if err != nil {
		return nil, err
	}

	if len(list) > 0 {
		return list[0], nil
	}

	return out, nil
}

// Gets 读取多条类型
func (s *sProductItemUnit) Gets(ctx context.Context, id any) (list []*entity.ProductItemUnit, err error) {
	err = dao.ProductItemUnit.Ctx(ctx).WherePri(id).Scan(&list)

	if err != nil {
		return nil, err
	}

	return list, nil
}

// Find 查询数据
func (s *sProductItemUnit) Find(ctx context.Context, in *do.ProductItemUnitListInput) (out []*entity.ProductItemUnit, err error) {
	out, err = dao.ProductItemUnit.Find(ctx, in)

	return out, err
}

// List 分页读取
func (s *sProductItemUnit) List(ctx context.Context, in *do.ProductItemUnitListInput) (out *do.ProductItemUnitListOutput, err error) {
	out, err = dao.ProductItemUnit.List(ctx, in)

	return out, err
}

// Add 新增
func (s *sProductItemUnit) Add(ctx context.Context, in *do.ProductItemUnit) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ProductItemUnit.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sProductItemUnit) Edit(ctx context.Context, in *do.ProductItemUnit) (affected int64, err error) {
	affected, err = dao.ProductItemUnit.Edit(ctx, in.UnitId, in)
	if err != nil {
		return 0, err
	}
	return affected, err
}

// Remove 删除多条记录模式
func (s *sProductItemUnit) Remove(ctx context.Context, id any) (affected int64, err error) {
	affected, err = dao.ProductItemUnit.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sProductItemUnit) GetSkuUnitMap(ctx context.Context, itemIds []uint64) (map[uint64][]*model.ProductItemUnitVo, error) {
	q := &do.ProductItemUnitListInput{
		Where: do.ProductItemUnit{
			ItemId: itemIds,
		},
	}
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: dao.ProductItemUnit.Columns().ItemId,
	})
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductItemUnit.Columns().IsBase,
	})
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_ASC,
		Sidx: dao.ProductItemUnit.Columns().UnitRate,
	})
	list, err := s.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	out := make(map[uint64][]*model.ProductItemUnitVo)

	for _, item := range list {
		vo := &model.ProductItemUnitVo{
			ProductItemUnit: *item,
		}
		out[item.ItemId] = append(out[item.ItemId], vo)
	}
	return out, nil
}

func (s *sProductItemUnit) GetSkuUnitMapForBuyer(ctx context.Context, itemIds []uint64) (map[uint64][]*model.BuyerProductItemUnitVo, error) {
	q := &do.ProductItemUnitListInput{
		BaseList: ml.BaseList{Order: []*ml.BaseOrder{
			{
				Sidx: dao.ProductItemUnit.Columns().ItemId,
				Sort: ml.ORDER_BY_ASC,
			},
			{
				Sidx: dao.ProductItemUnit.Columns().UnitRate,
				Sort: ml.ORDER_BY_ASC,
			},
		},
		},
		Where: do.ProductItemUnit{
			ItemId: itemIds,
		},
	}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
			m := q.Builder().
				WhereOr(
					q.Builder().Where(dao.ProductItemUnit.Columns().IsSale, true),
				).
				WhereOr(
					q.Builder().Where(dao.ProductItemUnit.Columns().IsBase, true),
				)

			return q.Where(m)
		}),
		Symbol: ml.FIND_Func,
	})
	list, err := s.FindForBuyer(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}

	unitIds := gdb.ListItemValuesUnique(list, "UnitId")
	storeIds := gdb.ListItemValuesUnique(list, "StoreId")

	errProtocol := dao.StoreProtocolPrice.Ctx(ctx).
		WhereIn(dao.StoreProtocolPrice.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		WhereIn(dao.StoreProtocolPrice.Columns().StoreId, storeIds).
		WhereIn(dao.StoreProtocolPrice.Columns().UnitId, unitIds).
		ScanList(&list, "ProtocolPrice", "UnitId")
	if errProtocol != nil {
		return nil, errProtocol
	}

	var tags []*entity.StoreCustomerTag

	errTag := dao.StoreCustomerTag.DB().Model(dao.StoreCustomerTag.Table(), "sc").Safe().Ctx(ctx).
		Fields(
			"sc.*",
		).
		InnerJoin(dao.StoreTag.Table(), "st", "sc.tag_id = st.tag_id").
		WhereIn("sc.store_id", storeIds).
		Where("sc.buyer_store_id", service.BizCtx().GetStoreId(ctx)).
		Where("st.tag_state", consts.TagStateEnable).
		Scan(&tags)
	if errTag != nil {
		return nil, errTag
	}

	tagIds := gdb.ListItemValuesUnique(tags, "TagId")

	if len(tagIds) > 0 {
		errMember := dao.StoreMemberPrice.Ctx(ctx).
			WhereIn(dao.StoreMemberPrice.Columns().TagId, tagIds).
			WhereIn(dao.StoreMemberPrice.Columns().StoreId, storeIds).
			WhereIn(dao.StoreMemberPrice.Columns().UnitId, unitIds).
			ScanList(&list, "MemberPrice", "UnitId")
		if errMember != nil {
			return nil, errMember
		}
	}

	out := make(map[uint64][]*model.BuyerProductItemUnitVo)

	for _, item := range list {
		if item.ProtocolPrice != nil {
			item.SalePrice = item.ProtocolPrice.ProtocolPrice
			item.SalePriceFromType = consts.SalePriceFromTypeProtocol
		} else if item.MemberPrice != nil {
			item.SalePrice = item.MemberPrice.MemberPrice
			item.SalePriceFromType = consts.SalePriceFromTypeMember
		} else {
			item.SalePrice = item.ProductItemUnit.UnitPrice
			item.SalePriceFromType = consts.SalePriceFromTypeDefault
		}
		vo := &model.BuyerProductItemUnitVo{
			ProductItemUnit:   item.ProductItemUnit,
			ProtocolPrice:     item.ProtocolPrice,
			MemberPrice:       item.MemberPrice,
			SalePrice:         item.SalePrice,
			SalePriceFromType: item.SalePriceFromType,
		}
		out[item.ItemId] = append(out[item.ItemId], vo)
	}

	return out, nil
}

// GetSkuUnitRate 获取商品单位转化关系
func (s *sProductItemUnit) GetSkuUnitRate(ctx context.Context, itemId uint64, unitId int64) (float64, error) {
	if itemId == 0 || unitId == 0 {
		return 1, nil
	}
	units, err := dao.ProductItemUnit.Find(ctx, &do.ProductItemUnitListInput{
		Where: do.ProductItemUnit{
			ItemId: itemId,
		},
	})
	if err != nil {
		return 1, err
	}
	if len(units) == 0 {
		return 1, nil
	}

	mp := make(map[int64]float64)
	for _, item := range units {
		mp[item.UnitId] = item.UnitRate
	}
	if rate, ok := mp[unitId]; ok {
		return rate, nil
	}
	return 1, gerror.NewCode(code.ProductUnitNoExists)
}

// GetSkuUnitRateMp 获取商品单位转化关系
func (s *sProductItemUnit) GetSkuUnitRateMp(ctx context.Context, itemId []uint64) (map[uint64]map[int64]float64, error) {
	mp := make(map[uint64]map[int64]float64)
	for _, id := range itemId {
		if _, ok := mp[id]; !ok {
			mp[id] = make(map[int64]float64)
		}
	}
	units, err := dao.ProductItemUnit.Find(ctx, &do.ProductItemUnitListInput{
		Where: do.ProductItemUnit{
			ItemId: itemId,
		},
	})
	if err != nil {
		return mp, err
	}
	if len(units) == 0 {
		return mp, nil
	}

	for _, item := range units {
		if _, ok := mp[item.ItemId]; !ok {
			mp[item.ItemId] = make(map[int64]float64)
		}
		mp[item.ItemId][item.UnitId] = item.UnitRate
	}
	return mp, nil
}

// FindForBuyer 查询数据
func (s *sProductItemUnit) FindForBuyer(ctx context.Context, in *do.ProductItemUnitListInput) (out []*model.BuyerProductItemUnitVo, err error) {
	out = make([]*model.BuyerProductItemUnitVo, 0)
	unitList, errFind := dao.ProductItemUnit.Find(ctx, in)
	if errFind != nil {
		return nil, errFind
	}

	for _, unit := range unitList {
		out = append(out, &model.BuyerProductItemUnitVo{
			ProductItemUnit: *unit,
		})
	}

	return out, nil
}

func (s *sProductItemUnit) GetSkuUnitDefault(in []*model.ProductItemUnitVo) *model.ProductItemUnitVo {
	if len(in) == 0 {
		return nil
	}
	baseUnit := in[0]
	for i := range in {
		if in[i].IsBase {
			baseUnit = in[i]
			break
		}
	}
	return baseUnit
}

func (s *sProductItemUnit) GetSkuUnitName(in []*model.ProductItemUnitVo, uniItd uint64) string {
	if len(in) == 0 {
		return ""
	}
	for i := range in {
		if uint64(in[i].UnitId) == uniItd {
			return in[i].UnitName
		}
	}
	return ""
}

func (s *sProductItemUnit) GetSkuUnitSecond(in []*model.ProductItemUnitVo) *model.ProductItemUnitVo {
	if len(in) <= 1 {
		return nil
	}

	input := make([]*model.ProductItemUnitVo, 0)
	errScan := gconv.Scan(in, &input)
	if errScan != nil {
		return nil
	}

	sort.Slice(input, func(i, j int) bool {
		return input[i].UnitRate < input[j].UnitRate
	})

	return input[1]
}

func (s *sProductItemUnit) GetSkuUnitThird(in []*model.ProductItemUnitVo) *model.ProductItemUnitVo {
	if len(in) <= 2 {
		return nil
	}

	input := make([]*model.ProductItemUnitVo, 0)
	errScan := gconv.Scan(in, &input)
	if errScan != nil {
		return nil
	}

	sort.Slice(input, func(i, j int) bool {
		return input[i].UnitRate < input[j].UnitRate
	})

	return input[2]
}

func (s *sProductItemUnit) GetSkuUnitFormatString(in []*model.ProductItemUnitVo, quantity float64) string {
	if len(in) == 0 {
		return ""
	}

	input := make([]*model.ProductItemUnitVo, 0)
	errScan := gconv.Scan(in, &input)
	if errScan != nil {
		return ""
	}

	sort.Slice(input, func(i, j int) bool {
		return input[i].UnitRate > input[j].UnitRate
	})

	defaultUnit := s.GetSkuUnitDefault(in)
	//secondUnit := s.GetSkuUnitSecond(in)

	if len(in) == 1 {
		return fmt.Sprintf("%.2f%s", quantity, defaultUnit.UnitName)
	} else {
		if quantity >= 0 && quantity < input[len(in)-2].UnitRate {
			return fmt.Sprintf("%.2f%s", quantity, defaultUnit.UnitName)
		}
		if quantity < 0 && math.Abs(quantity) < input[len(in)-2].UnitRate {
			return fmt.Sprintf("%.2f%s", quantity, defaultUnit.UnitName)
		}
	}

	formatString := fmt.Sprintf("%.2f%s(", quantity, defaultUnit.UnitName)
	unitQuantity := quantity

	for i := range input {
		numUnit := float64(0)
		if quantity >= 0 {
			numUnit = math.Floor(unitQuantity / input[i].UnitRate)
		} else {
			numUnit = math.Ceil(unitQuantity / input[i].UnitRate)
		}

		modUnit := math.Mod(unitQuantity, input[i].UnitRate)
		if numUnit != 0 {
			if i == len(input)-1 {
				numUnit = unitQuantity / input[i].UnitRate
				formatString = formatString + fmt.Sprintf("%.2f%s", numUnit, input[i].UnitName)
				continue
			} else {
				formatString = formatString + fmt.Sprintf("%.0f%s", numUnit, input[i].UnitName)
			}
		}
		unitQuantity = modUnit
		if i == len(input)-2 && unitQuantity > 0 && unitQuantity < 1 && quantity > 0 {
			formatString = formatString + fmt.Sprintf("%.2f%s", unitQuantity, input[i].UnitName)
			continue
		}
		if i == len(input)-2 && unitQuantity > -1 && unitQuantity < 0 && quantity < 0 {
			formatString = formatString + fmt.Sprintf("%.2f%s", unitQuantity, input[i].UnitName)
			continue
		}
	}

	formatString = formatString + ")"

	return formatString
}
