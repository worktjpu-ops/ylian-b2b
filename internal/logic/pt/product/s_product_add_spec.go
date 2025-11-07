package product

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/array"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type (
	AddSkuAndSpecLogic struct {
		in      *model.SpuSpecAddInput
		storeId uint
	}
)

func NewAddSkuAndSpecLogic(in *model.SpuSpecAddInput) *AddSkuAndSpecLogic {
	return &AddSkuAndSpecLogic{in: in}
}

// Do 添加或者编辑商品
func (t *AddSkuAndSpecLogic) Do(ctx context.Context) error {
	t.storeId = service.BizCtx().GetStoreId(ctx)
	//开启事务
	errTX := dao.ProductBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := t.checkParams(ctx); err != nil {
			return err
		}
		if err := t.updateAllSkuSpec(ctx); err != nil {
			return err
		}
		if err := t.addSku(ctx); err != nil {
			return err
		}
		return nil
	})
	if errTX != nil {
		return gerror.WrapCode(code.ProductCreateFail, errTX)
	}

	return nil
}

func (t *AddSkuAndSpecLogic) checkParams(ctx context.Context) error {
	productSpec, errProductSpec := dao.ProductSpec.Find(ctx, &do.ProductSpecListInput{
		Where: do.ProductSpec{
			ProductId: t.in.ProductId,
		},
	})
	if errProductSpec != nil {
		return errProductSpec
	}
	specMp := make(map[string]*entity.ProductSpec)
	for _, s := range productSpec {
		specMp[s.SpecName] = s
	}
	productSpecItem, errProductSpecItem := dao.ProductSpecItem.Find(ctx, &do.ProductSpecItemListInput{
		Where: do.ProductSpecItem{
			ProductId: t.in.ProductId,
		},
	})
	if errProductSpecItem != nil {
		return errProductSpecItem
	}
	specItemMp := make(map[int64]map[string]*entity.ProductSpecItem)
	for _, s := range productSpecItem {
		if _, ok := specItemMp[s.SpecId]; !ok {
			specItemMp[s.SpecId] = make(map[string]*entity.ProductSpecItem)
		}
		specItemMp[s.SpecId][s.SpecItemName] = s
	}
	specUniqMap := make(map[string]struct{})
	if len(t.in.Spec) > 3 {
		return gerror.NewCode(gcode.CodeValidationFailed, "规格不能超过3个")
	}
	// 检查旧规格和规格值是否存在
	// 简称规格名是否重复
	for _, s := range t.in.Spec {
		if g.IsEmpty(s.Spec.Name) || g.IsEmpty(s.SpecItems) {
			return gerror.NewCode(gcode.CodeValidationFailed, "规格名称和规格值不能为空")
		}
		if _, ok := specUniqMap[s.Spec.Name]; ok {
			return gerror.NewCodef(gcode.CodeValidationFailed, "规格名称[%s]重复", s.Spec.Name)
		}
		specUniqMap[s.Spec.Name] = struct{}{}
		if !g.IsEmpty(s.Spec.Key) {
			if _, ok := specMp[s.Spec.Name]; !ok {
				return gerror.NewCodef(gcode.CodeValidationFailed, "规格名称[%s]不存在", s.Spec.Name)
			}
			for _, si := range s.SpecItems {
				if g.IsEmpty(si.Key) {
					continue
				}
				if _, ok := specItemMp[specMp[s.Spec.Name].SpecId][si.Name]; !ok {
					return gerror.NewCodef(gcode.CodeValidationFailed, "规格值[%s]不存在", si.Name)
				}
			}
		} else {
			for _, si := range s.SpecItems {
				if !g.IsEmpty(si.Key) {
					return gerror.NewCodef(gcode.CodeValidationFailed, "规格值[%s]数据错误", si.Name)
				}
			}
		}
	}
	if err := t.checkSpecValid(ctx); err != nil {
		return err
	}
	if err := t.checkSkus(ctx); err != nil {
		return err
	}

	return nil
}

// checkSpecValid 检查规格和规格值是否合法
func (t *AddSkuAndSpecLogic) checkSpecValid(ctx context.Context) error {

	type SpecVo [2]model.SpecEditVo
	specMp := make(map[string]map[string]SpecVo)
	for _, s := range t.in.Spec {
		for _, si := range s.SpecItems {
			if _, ok := specMp[s.Spec.Name]; !ok {
				specMp[s.Spec.Name] = make(map[string]SpecVo)
			}
			specMp[s.Spec.Name][si.Name] = SpecVo{s.Spec, si}
		}
	}
	for _, sku := range t.in.Skus {
		for _, s := range sku.Specs {
			if _, ok := specMp[s.SpecName]; !ok {
				return gerror.NewCode(gcode.CodeValidationFailed, "sku规格数据错误")
			}
			if _, ok := specMp[s.SpecName][s.SpecItemName]; !ok {
				return gerror.NewCode(gcode.CodeValidationFailed, "sku规格值数据错误")
			}
		}
		for s := range specMp {
			isExists := false
			for si := range specMp[s] {
				for _, s1 := range sku.Specs {
					if s1.SpecName == s && s1.SpecItemName == si {
						isExists = true
					}
				}
			}
			if !isExists {
				return gerror.NewCode(gcode.CodeValidationFailed, "sku规格数据错误")
			}
		}
	}
	return nil
}

// checkSkus 检查sku
func (t *AddSkuAndSpecLogic) checkSkus(ctx context.Context) error {
	itemIds := make([]uint64, 0)
	for _, sku := range t.in.Skus {
		if !g.IsEmpty(sku.ItemId) {
			itemIds = append(itemIds, sku.ItemId)
		}
	}
	if len(itemIds) == 0 {
		return gerror.NewCode(gcode.CodeValidationFailed, "skus数据错误")
	}
	n, err := dao.ProductItem.Count(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId: itemIds,
		},
	})
	if err != nil {
		return err
	}
	if n != len(itemIds) {
		return gerror.NewCode(gcode.CodeValidationFailed, "skus数据错误")
	}

	return nil
}

// updateAllSkuSpec 更新旧sku的规格
func (t *AddSkuAndSpecLogic) updateAllSkuSpec(ctx context.Context) error {
	// 只更新，新增的规格
	for _, sku := range t.in.Skus {
		if g.IsEmpty(sku.ItemId) {
			continue
		}
		for _, s := range sku.Specs {
			spec, errSpec := dao.ProductSpec.FindOne(ctx, &do.ProductSpecListInput{
				Where: do.ProductSpec{
					ProductId: t.in.ProductId,
					SpecName:  s.SpecName,
				},
			})
			if errSpec != nil {
				return errSpec
			}
			specId := int64(0)

			if spec == nil {
				id, errSpecAdd := service.ProductSpec().Add(ctx, &do.ProductSpec{
					ProductId: t.in.ProductId,
					SpecName:  s.SpecName,
				})
				if errSpecAdd != nil {
					return errSpecAdd
				}
				specId = id
			} else {
				specId = spec.SpecId
			}

			specsItem, errSpecItem := dao.ProductSpecItem.Count(ctx, &do.ProductSpecItemListInput{
				BaseList: ml.BaseList{
					WhereExt: []*ml.WhereExt{
						{Column: dao.ProductSpecItem.Columns().SpecId, Val: specId, Symbol: ml.EQ},
						{Column: dao.ProductSpecItem.Columns().ItemId, Val: sku.ItemId, Symbol: ml.EQ},
						{Column: dao.ProductSpecItem.Columns().SpecItemName, Val: s.SpecItemName, Symbol: ml.EQ},
					},
				},
			})
			if errSpecItem != nil {
				return errSpecItem
			}
			if specsItem == 0 {
				_, errSpecItemAdd := service.ProductSpecItem().Add(ctx, &do.ProductSpecItem{
					ItemId:       sku.ItemId,
					ProductId:    t.in.ProductId,
					StoreId:      t.storeId,
					SpecId:       specId,
					SpecItemName: s.SpecItemName,
				})
				if errSpecItemAdd != nil {
					return errSpecItemAdd
				}
			}
		}
	}

	return nil
}

// addSku 新增sku
func (t *AddSkuAndSpecLogic) addSku(ctx context.Context) error {
	sku, err := t.findLatestSku(ctx)
	if err != nil {
		return err
	}

	minorInfo := &model.SkuMinorInfo{
		ProductStateId:    consts.ProductStateNormal,
		VerifyInventoryId: consts.FollowSystem,
		FreightUnitName:   "天",
		FreightType:       consts.FreightTypeFree,
	}
	for _, v := range t.in.Skus {
		if !g.IsEmpty(v.ItemId) {
			continue
		}
		if v.ItemNumber == "" {
			no, errGenPtSeq := service.ProductItem().GenPtSeq(ctx, 1)
			if errGenPtSeq != nil {
				return errGenPtSeq
			}
			v.ItemNumber = no[0]
		}

		productItem := do.ProductItem{
			ItemName:            sku.ItemName,
			ItemShort:           v.ItemShort,
			ItemImage:           sku.ItemImage,
			ProductId:           t.in.ProductId,
			ItemNumber:          v.ItemNumber,
			ItemBarcode:         v.ItemBarcode,
			ItemCostPrice:       sku.ItemCostPrice,
			ItemUnitPrice:       sku.ItemUnitPrice,
			ItemMarketPrice:     sku.ItemUnitPrice,
			ItemSpec:            "[]",
			SpecItemIds:         "",
			StoreId:             t.storeId,
			GroupId:             sku.GroupId,
			ItemIsMemDiscount:   sku.ItemIsMemDiscount,
			ItemMinSaleQuantity: sku.ItemMinSaleQuantity,
			FreightType:         minorInfo.FreightType,
			VerifyInventoryId:   minorInfo.VerifyInventoryId,
			MinorInfo:           gconv.String(minorInfo),
		}
		productItem.ItemEnable = consts.ProductStateNormal
		productItem.SaleAt = gtime.Now()
		if itemId, errProductItem := dao.ProductItem.Add(ctx, &productItem); errProductItem != nil {
			return errProductItem
		} else {
			v.ItemId = uint64(itemId)
			if errSaveSpec := t.addItemSpec(ctx, v.Specs, v.ItemId); errSaveSpec != nil {
				return errSaveSpec
			}
			if errSaveUnit := t.addItemUnit(ctx, v, sku); errSaveUnit != nil {
				return errSaveUnit
			}
			if err := t.updateProductItem(ctx, itemId); err != nil {
				return err
			}
		}
	}

	if errStock := t.saveProductInfo(ctx, t.in.ProductId); errStock != nil {
		return errStock
	}

	_, err = dao.ProductIndex.EditWhere(ctx, &do.ProductIndexListInput{
		Where: do.ProductIndex{
			ProductId: t.in.ProductId,
		},
	}, &do.ProductIndex{ProductStateId: consts.ProductStateNormal})
	if err != nil {
		return err
	}
	return nil
}

// addItemSpec 规格
func (t *AddSkuAndSpecLogic) addItemSpec(ctx context.Context, specs []*model.SaveSpec, itemId uint64) error {
	for _, s := range specs {
		if g.IsEmpty(s.SpecName) || g.IsEmpty(s.SpecItemName) {
			return gerror.NewCode(gcode.CodeValidationFailed, "规格名称和规格值不能为空")
		}
	}
	mp := make(map[string][]string)

	for _, s := range specs {
		mp[s.SpecName] = append(mp[s.SpecName], s.SpecItemName)
	}
	for specName, vals := range mp {
		spec, errSpec := dao.ProductSpec.FindOne(ctx, &do.ProductSpecListInput{
			Where: do.ProductSpec{ProductId: t.in.ProductId, SpecName: specName},
		})
		if errSpec != nil {
			return errSpec
		}
		specId := int64(0)

		if spec == nil {
			id, errSpecAdd := service.ProductSpec().Add(ctx, &do.ProductSpec{
				ProductId: t.in.ProductId, SpecName: specName,
			})
			if errSpecAdd != nil {
				return errSpecAdd
			}
			specId = id
		} else {
			specId = spec.SpecId
		}
		data := make([]*do.ProductSpecItem, 0)
		for _, specItemName := range vals {
			data = append(data, &do.ProductSpecItem{
				ItemId:       itemId,
				ProductId:    t.in.ProductId,
				StoreId:      t.storeId,
				SpecId:       specId,
				SpecItemName: specItemName,
			})
		}

		if len(data) > 0 {
			_, errSpecItemAdd := dao.ProductSpecItem.Saves(ctx, data)
			if errSpecItemAdd != nil {
				return errSpecItemAdd
			}
		}
	}

	return nil
}

// addItemUnit 单位
func (t *AddSkuAndSpecLogic) addItemUnit(ctx context.Context, in *model.AddSku, sku *entity.ProductItem) error {
	units, errUnit := dao.ProductItemUnit.Find(ctx, &do.ProductItemUnitListInput{
		Where: do.ProductItemUnit{
			ProductId: t.in.ProductId,
			ItemId:    sku.ItemId,
		},
	})
	if errUnit != nil {
		return errUnit
	}

	data := make([]*do.ProductItemUnit, 0)

	for _, u := range units {
		d := &do.ProductItemUnit{
			UnitName:     u.UnitName,
			ItemId:       in.ItemId,
			ProductId:    sku.ProductId,
			StoreId:      t.storeId,
			IsBase:       u.IsBase,
			UnitPrice:    u.UnitPrice,
			UnitRate:     u.UnitRate,
			IsSale:       u.IsSale,
			IsPurchase:   u.IsPurchase,
			CostPrice:    u.CostPrice,
			MaxSalePrice: u.MaxSalePrice,
			MinSalePrice: u.MinSalePrice,
		}
		if u.IsBase {
			d.IsSaleDefault = true
			d.IsPurchaseDefault = true
		}
		data = append(data, d)
	}
	if len(data) > 0 {
		_, errUnit := dao.ProductItemUnit.Saves(ctx, data)
		if errUnit != nil {
			return errUnit
		}
	}

	return nil
}

func (t *AddSkuAndSpecLogic) updateProductItem(ctx context.Context, itemId int64) error {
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

// findISpecVo 商品规格
func (t *AddSkuAndSpecLogic) findISpecVo(ctx context.Context, itemId int64) ([]*model.ISpecVo, error) {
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

// saveProductInfo 保存商品信息
func (t *AddSkuAndSpecLogic) saveProductInfo(ctx context.Context, productId uint64) error {
	items, errFind2 := dao.ProductItem.Find(ctx, &do.ProductItemListInput{Where: do.ProductItem{ProductId: productId}})
	if errFind2 != nil {
		return errFind2
	}

	productInfo := &do.ProductInfo{
		ProductId: productId,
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
func (t *AddSkuAndSpecLogic) findLatestSku(ctx context.Context) (*entity.ProductItem, error) {
	q := &do.ProductItemListInput{}
	q.Where.ProductId = t.in.ProductId
	q.Order = append(q.Order, &ml.BaseOrder{
		Sort: ml.ORDER_BY_DESC,
		Sidx: dao.ProductItem.Columns().ItemId,
	})
	res, err := dao.ProductItem.FindOne(ctx, q)
	return res, err
}
