package product

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type (
	BaseLogic struct {
		in      *model.AddProductParams
		storeId uint
	}
)

// checkComParams 检查商品信息合法性
func (t *BaseLogic) checkComParams(ctx context.Context) error {
	for _, v := range t.in.Prices {
		if v.ItemCostPrice < 0 {
			return gerror.NewCode(gcode.CodeValidationFailed, "成本价不能小于0")
		}
		if v.ItemUnitPrice < 0 {
			return gerror.NewCode(gcode.CodeValidationFailed, "价格不能小于0")
		}
		if v.ItemCostPrice > 99999999 {
			return gerror.NewCode(gcode.CodeValidationFailed, "成本价不能大于99999999")
		}
		if v.ItemUnitPrice > 99999999 {
			return gerror.NewCode(gcode.CodeValidationFailed, "价格不能大于99999999")
		}
	}
	if err := t.checkUnits(ctx); err != nil {
		return err
	}
	if err := t.checkPrices(ctx); err != nil {
		return err
	}
	if err := t.checkDefaultUnit(ctx); err != nil {
		return err
	}
	if err := t.checkGroupId(ctx); err != nil {
		return err
	}
	if err := t.checkTag(ctx); err != nil {
		return err
	}
	if err := t.checkReleaseScope(ctx); err != nil {
		return err
	}

	if len(t.in.MinorInfo.Images) == 0 && t.in.ProductImage != "" {
		t.in.MinorInfo.Images = []string{t.in.ProductImage}
	}

	return nil
}

// checkUnits 检查商品单位
func (t *BaseLogic) checkUnits(ctx context.Context) error {
	if g.IsEmpty(t.in.Skus) {
		return nil
	}

	isBase := 0
	nameMp := make(map[string]int, len(t.in.Skus))
	for _, u := range t.in.Units {
		if g.IsEmpty(u.UnitName) {
			return gerror.NewCode(gcode.CodeValidationFailed, "单位名称不能为空")
		}
		if _, ok := nameMp[u.UnitName]; ok {
			return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("单位名称[%s]不能重复", u.UnitName))
		}
		nameMp[u.UnitName] = 1

		if u.IsBase {
			isBase++
		}
	}
	if isBase != 1 {
		return gerror.NewCode(gcode.CodeValidationFailed, "必须设定且只能设定一个基础单位")
	}

	barcodeMp := make(map[string]int, len(t.in.Skus))
	skuNumMp := make(map[string]int, len(t.in.Skus))
	for _, item := range t.in.Skus {

		if item.ItemBarcode != "" {
			if _, ok := barcodeMp[item.ItemBarcode]; ok {
				return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("条形码[%s]不能重复", item.ItemBarcode))
			}
			barcodeMp[item.ItemBarcode] = 1
		}
		if item.ItemNumber != "" {
			if _, ok := skuNumMp[item.ItemNumber]; ok {
				return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("商品编码[%s]不能重复", item.ItemNumber))
			}
			skuNumMp[item.ItemNumber] = 1
		}
	}
	q := dao.ProductItem.Ctx(ctx)
	q2 := dao.ProductItem.Ctx(ctx)

	skuNumList := make([]string, 0, len(t.in.Skus))
	barcodeList := make([]string, 0, len(t.in.Skus))
	if !g.IsEmpty(t.in.ProductId) {
		m := q.Builder()
		m2 := q2.Builder()
		for _, item := range t.in.Skus {
			if item.ItemNumber != "" {
				skuNumList = append(skuNumList, item.ItemNumber)
				m = m.WhereOr(
					q.Builder().
						Where(dao.ProductItem.Columns().StoreId, t.storeId).
						Where(dao.ProductItem.Columns().ItemNumber, item.ItemNumber).
						WhereNot(dao.ProductItem.Columns().ItemId, item.ItemId),
				)
			}

			if item.ItemBarcode != "" {
				barcodeList = append(barcodeList, item.ItemBarcode)
				m2 = m2.WhereOr(
					q2.Builder().
						Where(dao.ProductItem.Columns().StoreId, t.storeId).
						Where(dao.ProductItem.Columns().ItemBarcode, item.ItemBarcode).
						WhereNot(dao.ProductItem.Columns().ItemId, item.ItemId),
				)
			}
		}

		q = q.Where(m)

		q2 = q2.Where(m2)
	} else {
		for _, item := range t.in.Skus {
			if item.ItemNumber != "" {
				skuNumList = append(skuNumList, item.ItemNumber)
			}
			if item.ItemBarcode != "" {
				barcodeList = append(barcodeList, item.ItemBarcode)
			}
		}
		q = q.
			WhereIn(dao.ProductItem.Columns().ItemNumber, skuNumList).
			Where(dao.ProductItem.Columns().StoreId, t.storeId)

		q2 = q2.
			WhereIn(dao.ProductItem.Columns().ItemBarcode, barcodeList).
			Where(dao.ProductItem.Columns().StoreId, t.storeId)

	}
	if len(skuNumList) > 0 {
		n, err := q.Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return gerror.NewCode(gcode.CodeValidationFailed, "商品编码不能重复")
		}
	}
	if len(barcodeList) > 0 {
		n, err := q2.Count()
		if err != nil {
			return err
		}
		if n > 0 {
			return gerror.NewCode(gcode.CodeValidationFailed, "条形码不能重复")
		}
	}
	return nil
}

func (t *BaseLogic) checkPrices(ctx context.Context) error {
	pMp := make(map[string]*model.AddSkuPrice, len(t.in.Prices))
	for _, item := range t.in.Prices {
		if _, ok := pMp[item.UnitName]; ok {
			return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("单位[%s]不能重复", item.UnitName))
		}
		pMp[item.UnitName] = item
	}
	for _, item := range t.in.Units {
		if _, ok := pMp[item.UnitName]; !ok {
			return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("单位[%s]的价格不存在", item.UnitName))
		}
	}
	return nil
}
func (t *BaseLogic) checkDefaultUnit(ctx context.Context) error {
	mp := make(map[string]*model.AddSkuUnit, len(t.in.Prices))
	for _, item := range t.in.Units {
		if _, ok := mp[item.UnitName]; !ok {
			mp[item.UnitName] = item
		}
	}

	if _, ok := mp[t.in.DefaultUnit.StockUnitName]; !ok {
		return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("默认库存单位[%s]不存在", t.in.DefaultUnit))
	}
	if _, ok := mp[t.in.DefaultUnit.SaleUnitName]; !ok {
		return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("默认销售单位[%s]不存在", t.in.DefaultUnit))
	}
	if _, ok := mp[t.in.DefaultUnit.PurchaseUnitName]; !ok {
		return gerror.NewCode(gcode.CodeValidationFailed, fmt.Sprintf("默认采购单位[%s]不存在", t.in.DefaultUnit))
	}
	return nil
}

// checkGroupId 检查分组id
func (t *BaseLogic) checkGroupId(ctx context.Context) error {
	if g.IsEmpty(t.in.GroupId) {
		d, err := service.ProductGroup().GetDefaultGroup(ctx, t.storeId)
		if err != nil {
			return err
		}
		t.in.GroupId = []uint{uint(d.GroupId)}
		return nil
	}
	res, err := service.ProductGroup().Find(ctx, &do.ProductGroupListInput{
		Where: do.ProductGroup{GroupId: t.in.GroupId},
	})
	if err != nil {
		return err
	}
	if res == nil || len(res) == 0 || (res[0].StoreId != 0 && res[0].StoreId != service.BizCtx().GetStoreId(ctx)) {
		return gerror.NewCode(code.ProductGroupNoExists)
	}
	//for _, v := range res {
	//	if !v.GroupIsEnable {
	//		return gerror.NewCode(code.ProductGroupNoExists, "分组已禁用")
	//	}
	//}
	return err
}

// checkGroupId 检查分组id
func (t *BaseLogic) checkTag(ctx context.Context) error {
	if g.IsEmpty(t.in.ProductTags) {
		return nil
	}
	query := &do.ProductTagListInput{
		Where: do.ProductTag{
			Id: t.in.ProductTags,
		},
	}
	query.WhereExt = append(query.WhereExt, &ml.WhereExt{
		Val: ml.QueryFunc(func(q *gdb.Model) *gdb.Model {
			m := q.Builder().
				WhereOr(
					q.Builder().Where(dao.ProductTag.Columns().StoreId, t.storeId),
				).
				WhereOr(
					q.Builder().Where(dao.ProductTag.Columns().StoreId, 0).Where(dao.ProductTag.Columns().BuildIn, true),
				)

			return q.Where(m)
		}),
		Symbol: ml.FIND_Func,
	})
	res, err := service.ProductTag().Find(ctx, query)
	if err != nil {
		return err
	}
	if res == nil {
		return gerror.NewCode(code.ProductTagNoExists)
	}
	for _, v := range res {
		if !v.Enable {
			return gerror.NewCode(code.ProductTagNoExists, "标签已禁用")
		}
	}
	return err
}

// checkReleaseScope 检查发布范围
func (t *BaseLogic) checkReleaseScope(ctx context.Context) error {
	scopeOpt := make(map[model.ScopeOptEnum]bool)

	scopeOpt[t.in.ScopeOpt] = true
	if len(scopeOpt) > 1 {
		return gerror.New("不能同时存在多种可见范围类型")
	}
	if t.in.ScopeOpt != consts.ScopeOptIn && t.in.ScopeOpt != consts.ScopeOptNot {
		t.in.Scope = nil
		return nil
	}
	scopeTag := make([]int64, 0, 10)
	scopeStore := make([]int64, 0, 10)
	for _, s := range t.in.Scope {
		if s.ScopeObj == consts.ScopeObjTag {
			scopeTag = append(scopeTag, s.ScopeVal)
		} else if s.ScopeObj == consts.ScopeObjStore {
			scopeStore = append(scopeStore, s.ScopeVal)
		}
	}
	if len(scopeTag) > 0 {
		tags, errStoreTag := service.StoreTag().Find(ctx, &do.StoreTagListInput{
			Where: do.StoreTag{
				TagId:   scopeTag,
				StoreId: t.storeId,
			},
		})
		if errStoreTag != nil {
			return errStoreTag
		}
		if len(tags) != len(scopeTag) {
			return gerror.NewCode(code.TagNoExists)
		}
	}
	if len(scopeStore) > 0 {
		stores, errStoreBase := service.StoreBase().Find(ctx, &model.StoreBaseListInput{
			Where: do.StoreBase{
				StoreId: scopeStore,
			},
		})
		if errStoreBase != nil {
			return errStoreBase
		}
		if len(stores) != len(scopeStore) {
			return gerror.NewCode(code.StoreNoExists)
		}
	}
	return nil
}

// getBaseUnit 获取基本单位
func (t *BaseLogic) getBaseUnit(ctx context.Context, sku *model.AddSku) (*model.AddSkuUnit, *model.AddSkuPrice, error) {
	if t.in.IsExport {
		for _, u := range sku.Units {
			if u.IsBase {
				for _, p := range sku.Prices {
					if p.UnitName == u.UnitName {
						return u, p, nil
					}
				}
			}
		}
	} else {
		for _, u := range t.in.Units {
			if u.IsBase {
				for _, p := range t.in.Prices {
					if p.UnitName == u.UnitName {
						return u, p, nil
					}
				}
			}
		}
	}

	return nil, nil, gerror.New("基本单位不存在")
}

// SaveProduct 添加或者编辑商品
func (t *BaseLogic) getUnitPriceRange(ctx context.Context) (float64, float64) {
	//商品价格最大值及最小值
	var unitPriceMin float64 = -1
	var unitPriceMax float64 = 0

	for _, v := range t.in.Prices {
		if unitPriceMin == -1 {
			unitPriceMin = v.ItemUnitPrice
		}

		if v.ItemUnitPrice < unitPriceMin {
			unitPriceMin = v.ItemUnitPrice
		}

		if v.ItemUnitPrice > unitPriceMax {
			unitPriceMax = v.ItemUnitPrice
		}
	}
	return unitPriceMin, unitPriceMax
}

// saveProductInfo 保存商品信息
func (t *BaseLogic) saveProductInfo(ctx context.Context, productId uint64) error {
	items, errFind2 := dao.ProductItem.Find(ctx, &do.ProductItemListInput{Where: do.ProductItem{ProductId: productId}})
	if errFind2 != nil {
		return errFind2
	}

	productInfo := &do.ProductInfo{
		ProductId:     productId,
		ProductDetail: t.in.ProductDetail,
	}

	productSpec := make([]*model.ISpecVo, 0, len(t.in.Skus))
	if len(items) > 0 {
		for _, v := range items {
			itemSpec := make([]*model.ISpecVo, 0)
			if errUnmarshal := json.Unmarshal([]byte(v.ItemSpec), &itemSpec); errUnmarshal != nil {
				return errUnmarshal
			}

			productSpec = append(productSpec, itemSpec...)
		}
	}

	productInfo.ProductSpec = gconv.String(productSpec)
	productInfo.SpecIds = gstr.JoinAny(array.Column(productSpec, "id"), ",")

	if _, errProductInfo := dao.ProductInfo.Save(ctx, productInfo); errProductInfo != nil {
		return errProductInfo
	}
	return nil
}

// addReleaseScope 发布范围
func (t *BaseLogic) addReleaseScope(ctx context.Context, productId uint64) error {
	if len(t.in.Scope) == 0 {
		return nil
	}
	data := make([]*do.ProductReleaseScope, 0, len(t.in.Scope))
	for i := range t.in.Scope {
		d := do.ProductReleaseScope{
			StoreId:   t.storeId,
			ItemId:    0,
			ProductId: productId,
			ScopeOpt:  t.in.ScopeOpt,
			ScopeObj:  t.in.Scope[i].ScopeObj,
			ScopeVal:  t.in.Scope[i].ScopeVal,
		}
		data = append(data, &d)
	}
	_, err := dao.ProductReleaseScope.Saves(ctx, data)
	return err
}

// bindTagsToProduct 绑定标签
func (t *BaseLogic) bindTagsToProduct(ctx context.Context, productId uint64) error {
	q := &do.ProductBindTagListInput{
		Where: do.ProductBindTag{
			ProductId: productId,
		},
	}
	if len(t.in.ProductTags) > 0 {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.ProductBindTag.Columns().TagId,
			Val:    t.in.ProductTags,
			Symbol: ml.NOT_IN,
		})
	}

	if _, errRemove := dao.ProductBindTag.RemoveWhere(ctx, q); errRemove != nil {
		return errRemove
	}

	if len(t.in.ProductTags) == 0 {
		return nil
	}
	data := make([]*do.ProductBindTag, 0, len(t.in.ProductTags))
	for _, v := range t.in.ProductTags {
		d := do.ProductBindTag{
			ProductId: productId,
			TagId:     v,
		}
		data = append(data, &d)
	}
	_, err := dao.ProductBindTag.Saves(ctx, data)
	return err
}

// bindGroupsToProduct 绑定分组
func (t *BaseLogic) bindGroupsToProduct(ctx context.Context, productId uint64) error {
	if len(t.in.GroupId) == 0 {
		return nil
	}
	q := &do.ProductSpuGroupListInput{
		Where: do.ProductSpuGroup{
			ProductId: productId,
		},
	}
	if len(t.in.GroupId) > 0 {
		q.WhereExt = append(q.WhereExt, &ml.WhereExt{
			Column: dao.ProductSpuGroup.Columns().GroupId,
			Val:    t.in.GroupId,
			Symbol: ml.NOT_IN,
		})
	}

	if _, errRemove := dao.ProductSpuGroup.RemoveWhere(ctx, q); errRemove != nil {
		return errRemove
	}

	data := make([]*do.ProductSpuGroup, 0, len(t.in.GroupId))
	for _, v := range t.in.GroupId {
		d := do.ProductSpuGroup{
			ProductId: productId,
			GroupId:   v,
		}
		data = append(data, &d)
	}
	_, err := dao.ProductSpuGroup.Saves(ctx, data)
	return err
}

// findISpecVo 商品规格
func (t *BaseLogic) findISpecVo(ctx context.Context, itemId int64) ([]*model.ISpecVo, error) {
	out := make([]*model.ISpecVo, 0, 10)

	specsItem, errSpecItem := service.ProductSpecItem().Find(ctx, &do.ProductSpecItemListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.ProductSpecItem.Columns().ItemId, Val: itemId, Symbol: ml.IN},
			},
		},
	})
	if errSpecItem != nil {
		return nil, errSpecItem
	}

	specIds := make([]int64, 0, 10)
	for i := range specsItem {
		specIds = append(specIds, specsItem[i].SpecId)
	}
	specs, errSpec := service.ProductSpec().Find(ctx, &do.ProductSpecListInput{
		BaseList: ml.BaseList{
			WhereExt: []*ml.WhereExt{
				{Column: dao.ProductSpec.Columns().SpecId, Val: specIds, Symbol: ml.IN},
			},
		},
	})
	if errSpec != nil {
		return nil, errSpec
	}

	for i := range specs {
		for j := range specsItem {
			if specs[i].SpecId == specsItem[j].SpecId {
				out = append(out, &model.ISpecVo{
					Id:   specs[i].SpecId,
					Name: specs[i].SpecName,
					Item: model.ISpecItemVo{
						Id:   specsItem[j].SpecItemId,
						Name: specsItem[j].SpecItemName,
					},
				})
				break
			}
		}
	}

	return out, nil
}

func (t *BaseLogic) updateProductItem(ctx context.Context, itemId int64) error {
	// 更新商品规格
	spec, errSpec := t.findISpecVo(ctx, itemId)
	if errSpec != nil {
		return errSpec
	}
	_, errEditSpec := dao.ProductItem.EditWhere(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId: itemId,
		},
	}, &do.ProductItem{ItemSpec: gconv.String(spec)})

	if errEditSpec != nil {
		return errEditSpec
	}

	// 更新商品单位
	unit, errFind2 := dao.ProductItemUnit.FindOne(ctx, &do.ProductItemUnitListInput{
		Where: do.ProductItemUnit{
			ItemId: itemId,
			IsBase: true,
		},
	})
	if errFind2 != nil {
		return errFind2
	}
	_, errEditUnit := dao.ProductItem.EditWhere(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId: itemId,
		},
	}, &do.ProductItem{UnitId: unit.UnitId})

	if errEditUnit != nil {
		return errEditUnit
	}
	return nil
}
