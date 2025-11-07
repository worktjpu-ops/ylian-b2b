package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/core/ml"
)

type (
	EditProductLogic struct {
		BaseLogic
	}
)

func NewEditProductLogic(in *model.AddProductParams) *EditProductLogic {
	return &EditProductLogic{
		BaseLogic{
			in: in,
		},
	}
}

// Do 添加或者编辑商品
func (t *EditProductLogic) Do(ctx context.Context) (productId uint64, err error) {
	t.storeId = service.BizCtx().GetStoreId(ctx)
	// 检查商品
	if errCheck := t.checkComParams(ctx); errCheck != nil {
		return 0, errCheck
	}
	if errCheck := t.checkEditParams(ctx); errCheck != nil {
		return 0, errCheck
	}
	productId = t.in.ProductId

	productIndex := &do.ProductIndex{
		ProductId:            productId,
		ProductName:          t.in.ProductName,
		ProductNameIndex:     t.in.ProductNameIndex,
		GroupId:              t.in.GroupId[0],
		StoreId:              t.storeId,
		ProductInventoryLock: t.in.ProductInventoryLock,
		ProductImage:         t.in.ProductImage,
		ProductOrder:         t.in.ProductOrder,
	}
	productBase := &do.ProductBase{
		ProductId:    productId,
		ProductName:  t.in.ProductName,
		ProductTips:  t.in.ProductName,
		ProductImage: t.in.ProductImage,
		StoreId:      t.storeId,
	}

	//开启事务
	errTX := dao.ProductBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, errProductBase := dao.ProductBase.Save(ctx, productBase); errProductBase != nil {
			return errProductBase
		}

		if errReleaseScope := t.editReleaseScope(ctx, productId); errReleaseScope != nil {
			return errReleaseScope
		}

		if err := t.bindTagsToProduct(ctx, productId); err != nil {
			return err
		}
		if err := t.bindGroupsToProduct(ctx, productId); err != nil {
			return err
		}
		if _, errProductIndex := dao.ProductIndex.Save(ctx, productIndex); errProductIndex != nil {
			return errProductIndex
		}

		for _, v := range t.in.Skus {

			_, price, errUnit := t.getBaseUnit(ctx, v)
			if errUnit != nil {
				return errUnit
			}
			if v.ItemNumber == "" {
				no, errGenPtSeq := service.ProductItem().GenPtSeq(ctx, 1)
				if errGenPtSeq != nil {
					return errGenPtSeq
				}
				v.ItemNumber = no[0]
			}
			productItem := do.ProductItem{
				ItemId:    v.ItemId,
				ItemName:  t.in.ProductName,
				ItemShort: v.ItemShort,
				ItemImage: t.in.ProductImage,
				//UnitId:              baseUnit.UnitId,
				ProductId:           productId,
				ItemNumber:          v.ItemNumber,
				ItemBarcode:         v.ItemBarcode,
				ItemCostPrice:       price.ItemCostPrice,
				ItemUnitPrice:       price.ItemUnitPrice,
				ItemMarketPrice:     price.ItemUnitPrice,
				ItemSpec:            "[]",
				SpecItemIds:         "",
				StoreId:             t.storeId,
				GroupId:             t.in.GroupId[0],
				ItemIsChange:        true,
				ItemIsMemDiscount:   t.in.MinorInfo.ItemIsMemDiscount,
				ItemMinSaleQuantity: t.in.MinorInfo.MiniSaleQuantity,
				ItemMinQuantity:     v.ItemMinQuantity,
				ItemMaxQuantity:     v.ItemMaxQuantity,
				FreightType:         t.in.MinorInfo.FreightType,
				VerifyInventoryId:   t.in.MinorInfo.VerifyInventoryId,
				MinorInfo:           gconv.String(t.in.MinorInfo),
			}
			productItem.ItemEnable = t.in.MinorInfo.ProductStateId

			if _, errProductItem := dao.ProductItem.Save(ctx, &productItem); errProductItem != nil {
				return errProductItem
			}

			//if errSaveSpec := t.editItemSpec(ctx, v, productId); errSaveSpec != nil {
			//	return errSaveSpec
			//}
			if errSaveUnit := t.editItemUnit(ctx, v, productId); errSaveUnit != nil {
				return errSaveUnit
			}

			if err := t.updateProductItem(ctx, int64(v.ItemId)); err != nil {
				return err
			}
		}

		if errStock := t.saveProductInfo(ctx, productId); errStock != nil {
			return errStock
		}

		if err := t.updateImage(ctx); err != nil {
			return err
		}
		if err := t.updateProductIndex(ctx); err != nil {
			return err
		}

		return nil
	})
	if errTX != nil {
		return 0, gerror.WrapCode(code.ProductCreateFail, errTX)
	}

	return productId, nil
}

func (t *EditProductLogic) checkEditParams(ctx context.Context) error {
	pt, errGetPt := dao.ProductIndex.Get(ctx, t.in.ProductId)
	if errGetPt != nil {
		return errGetPt
	}
	if pt == nil {
		g.Log().Errorf(ctx, "商品[%v]不存在", t.in.ProductId)
		return gerror.NewCode(code.ProductNoExists)
	}
	ids := make([]uint64, 0, len(t.in.Skus))
	for i := range t.in.Skus {
		if !g.IsEmpty(t.in.Skus[i].ItemId) {
			ids = append(ids, t.in.Skus[i].ItemId)
		} else {
			return gerror.NewCode(code.ProductCreateFail, "商品SKU不能为空")
		}
	}

	if len(ids) > 0 {
		items, errItemGet := dao.ProductItem.Gets(ctx, ids)
		if errItemGet != nil {
			return errItemGet
		}
		if len(items) == 0 {
			g.Log().Errorf(ctx, "商品SKU[%v]不存在", ids)
			return gerror.NewCode(code.ProductCreateFail, "商品SKU不存在不能更新")
		}
		for i := range items {
			if items[i].ProductId != t.in.ProductId {
				g.Log().Errorf(ctx, "商品SKU[%v]不属于该商品[%v]", items[i].ItemId, t.in.ProductId)
				return gerror.NewCode(code.ProductCreateFail, "商品SKU不属于该商品不能更新")
			}
		}
		for i := range ids {
			exists := false
			for j := range items {
				if items[i].ItemId == ids[j] {
					exists = true
				}
			}
			if !exists {
				g.Log().Errorf(ctx, "商品SKU[%v]不存在", ids[i])
				return gerror.NewCode(code.ProductCreateFail, "商品SKU不存在不能更新")
			}
		}
	}
	return nil
}

// editReleaseScope 发布范围
func (t *EditProductLogic) editReleaseScope(ctx context.Context, productId uint64) error {
	_, errRemove := dao.ProductReleaseScope.RemoveWhere(ctx, &do.ProductReleaseScopeListInput{
		Where: do.ProductReleaseScope{
			StoreId:   t.storeId,
			ProductId: productId,
			ItemId:    0,
		},
	})
	if errRemove != nil {
		return errRemove
	}
	if len(t.in.Scope) == 0 {
		return nil
	}
	return t.addReleaseScope(ctx, productId)
}

// editItemSpec 规格
func (t *EditProductLogic) editItemSpec(ctx context.Context, in *model.AddSku, productId uint64) error {
	for _, s := range in.Specs {
		if g.IsEmpty(s.SpecName) || g.IsEmpty(s.SpecItemName) {
			return gerror.NewCode(gcode.CodeValidationFailed, "规格名称和规格值不能为空")
		}
	}
	for _, s := range in.Specs {
		spec, errSpec := dao.ProductSpec.FindOne(ctx, &do.ProductSpecListInput{
			BaseList: ml.BaseList{
				WhereExt: []*ml.WhereExt{
					{Column: dao.ProductSpec.Columns().ProductId, Val: productId, Symbol: ml.EQ},
					{Column: dao.ProductSpec.Columns().SpecName, Val: s.SpecName, Symbol: ml.EQ},
				},
			},
		})
		if errSpec != nil {
			return errSpec
		}
		specId := int64(0)

		if spec == nil {
			id, errSpecAdd := service.ProductSpec().Add(ctx, &do.ProductSpec{
				ProductId: productId,
				StoreId:   t.storeId,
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
					{Column: dao.ProductSpecItem.Columns().ItemId, Val: in.ItemId, Symbol: ml.EQ},
					{Column: dao.ProductSpecItem.Columns().SpecItemName, Val: s.SpecItemName, Symbol: ml.EQ},
				},
			},
		})
		if errSpecItem != nil {
			return errSpecItem
		}
		if specsItem == 0 {
			_, errSpecItemAdd := service.ProductSpecItem().Add(ctx, &do.ProductSpecItem{
				ItemId:       in.ItemId,
				ProductId:    productId,
				StoreId:      t.storeId,
				SpecId:       specId,
				SpecItemName: s.SpecItemName,
			})
			if errSpecItemAdd != nil {
				return errSpecItemAdd
			}
		}
	}

	return nil
}

// editItemUnit 单位
func (t *EditProductLogic) editItemUnit(ctx context.Context, in *model.AddSku, productId uint64) error {
	oldUnit, errFind := dao.ProductItemUnit.Find(ctx, &do.ProductItemUnitListInput{
		Where: do.ProductItemUnit{
			ItemId: in.ItemId,
		},
	})
	if errFind != nil {
		return errFind
	}
	delIds := make([]int64, 0, len(t.in.Units))
	for _, u1 := range oldUnit {
		isExists := false
		for _, u2 := range t.in.Units {
			if u1.UnitName == u2.UnitName {
				isExists = true
				break
			}
		}
		if !isExists {
			delIds = append(delIds, u1.UnitId)
		}
	}
	if len(delIds) > 0 {
		_, errRemoveWhere := dao.StoreMemberPrice.RemoveWhere(ctx, &do.StoreMemberPriceListInput{
			BaseList: ml.BaseList{
				WhereExt: []*ml.WhereExt{
					{Column: dao.StoreMemberPrice.Columns().UnitId, Val: delIds, Symbol: ml.IN},
					{Column: dao.StoreMemberPrice.Columns().ItemId, Val: in.ItemId, Symbol: ml.EQ},
				},
			},
		})
		if errRemoveWhere != nil {
			return errRemoveWhere
		}

		_, errRemoveWhere = dao.StoreProtocolPrice.RemoveWhere(ctx, &do.StoreProtocolPriceListInput{
			BaseList: ml.BaseList{
				WhereExt: []*ml.WhereExt{
					{Column: dao.StoreProtocolPrice.Columns().UnitId, Val: delIds, Symbol: ml.IN},
					{Column: dao.StoreProtocolPrice.Columns().ItemId, Val: in.ItemId, Symbol: ml.EQ},
				},
			},
		})
		if errRemoveWhere != nil {
			return errRemoveWhere
		}

		_, errRemoveWhere = dao.ProductItemUnit.RemoveWhere(ctx, &do.ProductItemUnitListInput{
			BaseList: ml.BaseList{
				WhereExt: []*ml.WhereExt{
					{Column: dao.ProductItemUnit.Columns().UnitId, Val: delIds, Symbol: ml.IN},
					{Column: dao.ProductItemUnit.Columns().ItemId, Val: in.ItemId, Symbol: ml.EQ},
				},
			},
		})
		if errRemoveWhere != nil {
			return errRemoveWhere
		}
	}

	data := make([]*do.ProductItemUnit, 0)
	mp := make(map[string]*model.AddSkuPrice, 10)
	for _, p := range t.in.Prices {
		mp[p.UnitName] = p
	}
	for _, u := range t.in.Units {
		if p, ok := mp[u.UnitName]; ok {
			d := &do.ProductItemUnit{
				UnitName:          u.UnitName,
				ItemId:            in.ItemId,
				ProductId:         productId,
				StoreId:           t.storeId,
				IsBase:            u.IsBase,
				UnitPrice:         p.ItemUnitPrice,
				UnitRate:          u.UnitRate,
				IsSale:            u.IsSale,
				IsPurchase:        u.IsPurchase,
				IsSaleDefault:     false,
				IsPurchaseDefault: false,
				CostPrice:         p.ItemCostPrice,
				MaxSalePrice:      p.MaxSalePrice,
				MinSalePrice:      p.MinSalePrice,
			}
			if t.in.DefaultUnit.PurchaseUnitName == u.UnitName {
				d.IsPurchaseDefault = true
			}
			if t.in.DefaultUnit.SaleUnitName == u.UnitName {
				d.IsSaleDefault = true
			}
			for _, u1 := range oldUnit {
				if u1.UnitName == u.UnitName {
					d.UnitId = u1.UnitId
				}
			}
			data = append(data, d)
		}
	}
	if len(data) > 0 {
		_, errUnit := dao.ProductItemUnit.Saves(ctx, data)
		if errUnit != nil {
			return errUnit
		}
	}

	return nil
}

func (t *EditProductLogic) updateImage(ctx context.Context) error {
	if t.in.ProductImage != "" {
		_, err := dao.ProductItem.EditWhere(ctx, &do.ProductItemListInput{
			Where: do.ProductItem{
				ProductId: t.in.ProductId,
				ItemImage: "",
			},
		}, &do.ProductItem{ItemImage: t.in.ProductImage})
		if err != nil {
			return err
		}
	}
	return nil
}

func (t *EditProductLogic) updateProductIndex(ctx context.Context) error {
	type tmp struct {
		Min float64
		Max float64
	}
	var tmp1 tmp
	err := dao.ProductItemUnit.Ctx(ctx).Where(dao.ProductItemUnit.Columns().ProductId, t.in.ProductId).
		Fields("min(unit_price) as min,max(unit_price) as max").Scan(&tmp1)

	if err != nil {
		return err
	}

	n, err2 := dao.ProductItem.Ctx(ctx).Where(dao.ProductItem.Columns().ProductId, t.in.ProductId).
		Where(dao.ProductItem.Columns().ItemEnable, consts.ProductStateNormal).Count()

	if err2 != nil {
		return err2
	}

	d := &do.ProductIndex{ProductUnitPriceMin: tmp1.Min, ProductUnitPriceMax: tmp1.Max}
	if n > 0 {
		d.ProductStateId = consts.ProductStateNormal
	} else {
		d.ProductStateId = consts.ProductStateOffTheShelf
	}
	_, err = dao.ProductIndex.EditWhere(ctx, &do.ProductIndexListInput{
		Where: do.ProductIndex{
			ProductId: t.in.ProductId,
		},
	}, d)
	if err != nil {
		return err
	}

	return nil
}
