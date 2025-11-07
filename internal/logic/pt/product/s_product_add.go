package product

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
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
	AddProductLogic struct {
		BaseLogic
	}
)

func NewAddProductLogic(in *model.AddProductParams) *AddProductLogic {
	return &AddProductLogic{
		BaseLogic{
			in: in,
		},
	}
}

// Do 添加或者编辑商品
func (t *AddProductLogic) Do(ctx context.Context) (productId uint64, err error) {
	t.storeId = service.BizCtx().GetStoreId(ctx)
	// 检查商品
	if errCheck := t.checkComParams(ctx); errCheck != nil {
		return 0, errCheck
	}
	if errCheck := t.checkSpecValid(ctx); errCheck != nil {
		return 0, errCheck
	}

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

	//初始化默认值
	productIndex.ProductStateId = t.in.MinorInfo.ProductStateId
	productIndex.SaleAt = gtime.Now()
	productIndex.StoreIsSelfsupport = false // 是否自营(BOOL):1-自营;0-非自营
	productIndex.ProductSpEnable = false    // 供应商是否允许批发市场分销
	productIndex.ProductDistEnable = false  // 是否允许三级分销
	productIndex.StoreIsOpen = consts.StoreStatusOpen
	productIndex.StoreType = consts.StoreTypeSupplier
	productIndex.StoreCategoryIds = 1
	productIndex.KindId = consts.PRODUCT_KIND_ENTITY
	productIndex.ProductTransportId = consts.PtDeliveryExpress
	productIndex.ProductFrom = consts.PRODUCT_SOURCE_PUBLISH
	productIndex.ProductVerifyId = consts.PRODUCT_VERIFY_PASSED

	productBase.ProductBuyLimit = 0

	productIndex.ProductUnitPriceMin, productIndex.ProductUnitPriceMax = t.getUnitPriceRange(ctx)

	//开启事务
	errTX := dao.ProductBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		id, errProductBase := dao.ProductBase.Add(ctx, productBase)
		if errProductBase != nil {
			return errProductBase
		}
		productId = uint64(id)
		productIndex.ProductId = productId

		if errReleaseScope := t.addReleaseScope(ctx, productId); errReleaseScope != nil {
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
				ItemIsMemDiscount:   t.in.MinorInfo.ItemIsMemDiscount,
				ItemMinSaleQuantity: t.in.MinorInfo.MiniSaleQuantity,
				ItemMinQuantity:     v.ItemMinQuantity,
				ItemMaxQuantity:     v.ItemMaxQuantity,
				FreightType:         t.in.MinorInfo.FreightType,
				VerifyInventoryId:   t.in.MinorInfo.VerifyInventoryId,
				MinorInfo:           gconv.String(t.in.MinorInfo),
			}

			productItem.ItemEnable = t.in.MinorInfo.ProductStateId
			productItem.SaleAt = gtime.Now()
			if itemId, errProductItem := dao.ProductItem.Add(ctx, &productItem); errProductItem != nil {
				return errProductItem
			} else {
				v.ItemId = uint64(itemId)
				if errSaveSpec := t.addItemSpec(ctx, v, productId); errSaveSpec != nil {
					return errSaveSpec
				}
				if errSaveUnit := t.addItemUnit(ctx, v, productId); errSaveUnit != nil {
					return errSaveUnit
				}
				if err := t.updateProductItem(ctx, itemId); err != nil {
					return err
				}
			}
		}

		if errStock := t.saveProductInfo(ctx, productId); errStock != nil {
			return errStock
		}

		return nil
	})
	if errTX != nil {
		return 0, gerror.WrapCode(code.ProductCreateFail, errTX)
	}

	return productId, nil
}
func (t *AddProductLogic) checkSpecValid(ctx context.Context) error {
	specMp := make(map[string]map[string]bool)
	for _, v := range t.in.Skus {
		if len(v.Specs) > 3 {
			return gerror.NewCode(gcode.CodeValidationFailed, "规格不能超过3个")
		}
		specUniqMp := make(map[string]struct{})
		for _, s := range v.Specs {
			if g.IsEmpty(s.SpecName) || g.IsEmpty(s.SpecItemName) {
				return gerror.NewCode(gcode.CodeValidationFailed, "规格名称和规格值不能为空")
			}
			if _, ok := specUniqMp[s.SpecName]; ok {
				return gerror.NewCode(gcode.CodeValidationFailed, "规格名称不能重复")
			}
			specUniqMp[s.SpecName] = struct{}{}
			if _, ok := specMp[s.SpecName]; !ok {
				specMp[s.SpecName] = make(map[string]bool)
			}
			specMp[s.SpecName][s.SpecItemName] = true
		}
	}
	for _, sku := range t.in.Skus {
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

// addItemSpec 规格
func (t *AddProductLogic) addItemSpec(ctx context.Context, in *model.AddSku, productId uint64) error {
	for _, s := range in.Specs {
		if g.IsEmpty(s.SpecName) || g.IsEmpty(s.SpecItemName) {
			return gerror.NewCode(gcode.CodeValidationFailed, "规格名称和规格值不能为空")
		}
	}
	mp := make(map[string][]string)

	for _, s := range in.Specs {
		mp[s.SpecName] = append(mp[s.SpecName], s.SpecItemName)
	}
	for specName, vals := range mp {
		spec, errSpec := dao.ProductSpec.FindOne(ctx, &do.ProductSpecListInput{
			BaseList: ml.BaseList{
				WhereExt: []*ml.WhereExt{
					{Column: dao.ProductSpec.Columns().ProductId, Val: productId, Symbol: ml.EQ},
					{Column: dao.ProductSpec.Columns().SpecName, Val: specName, Symbol: ml.EQ},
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
				SpecName:  specName,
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
				ItemId:       in.ItemId,
				ProductId:    productId,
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
func (t *AddProductLogic) addItemUnit(ctx context.Context, in *model.AddSku, productId uint64) error {
	data := make([]*do.ProductItemUnit, 0)

	mp := make(map[string]*model.AddSkuPrice, 10)

	units := t.in.Units
	prices := t.in.Prices
	if t.in.IsExport {
		units = in.Units
		prices = in.Prices
	}
	for _, p := range prices {
		mp[p.UnitName] = p
	}
	for _, u := range units {
		if p, ok := mp[u.UnitName]; ok {
			d := &do.ProductItemUnit{
				UnitName:     u.UnitName,
				ItemId:       in.ItemId,
				ProductId:    productId,
				StoreId:      t.storeId,
				IsBase:       u.IsBase,
				UnitPrice:    p.ItemUnitPrice,
				UnitRate:     u.UnitRate,
				IsSale:       u.IsSale,
				IsPurchase:   u.IsPurchase,
				CostPrice:    p.ItemCostPrice,
				MaxSalePrice: p.MaxSalePrice,
				MinSalePrice: p.MinSalePrice,
			}
			if t.in.DefaultUnit.PurchaseUnitName == u.UnitName {
				d.IsPurchaseDefault = true
			}
			if t.in.DefaultUnit.SaleUnitName == u.UnitName {
				d.IsSaleDefault = true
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
