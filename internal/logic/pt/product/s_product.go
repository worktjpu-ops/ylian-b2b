package product

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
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
	"yinglianai.com/utility/fyexcel"
)

type sSellerProduct struct{}

func init() {
	service.RegisterSellerProduct(NewSellerProduct())
}

func NewSellerProduct() *sSellerProduct {
	return &sSellerProduct{}
}

func (s *sSellerProduct) AddProduct(ctx context.Context, in *model.AddProductParams) (productId uint64, err error) {
	return NewAddProductLogic(in).Do(ctx)
}
func (s *sSellerProduct) EditProduct(ctx context.Context, in *model.AddProductParams) (productId uint64, err error) {
	return NewEditProductLogic(in).Do(ctx)
}

// GetSpuList 商品搜索查询列表
func (s *sSellerProduct) GetSpuList(ctx context.Context, in *model.SellerSpuListInput) (out *model.SellerSpuListOutput, err error) {
	return NewSellerSpuListLogic(in).Do(ctx)
}

// ExportSpuList 商品搜索查询列表
func (s *sSellerProduct) ExportSpuList(ctx context.Context, in *model.SellerSpuListInput) error {
	sheetName := "Sheet1"
	customerListTable := fyexcel.TableMeta{
		Meta: []fyexcel.MetaCol{
			{Header: "商品名称", ColWidth: 25},
			{Header: "商品库存", ColWidth: 25},
			{Header: "销售数量", ColWidth: 25},
			{Header: "商品分组", ColWidth: 30},
			{Header: "商品标签", ColWidth: 30},
			{Header: "所属仓库", ColWidth: 30},
			{Header: "商品状态", ColWidth: 25},
			{Header: "创建时间", ColWidth: 30},
			{Header: "更新时间", ColWidth: 30},
		},
		HeaderNum:    1,
		IsNoShowDesc: true,
		IsNoShowEg:   true,
		IsExport:     true,
	}
	export := fyexcel.NewTableExport(customerListTable)
	in.Page = 1
	in.Size = 10000
	list, errList := s.GetSpuList(ctx, in)
	if errList != nil {
		return errList
	}
	stateMsg := map[model.ProductStateEnum]string{
		consts.ProductStateNormal:      "已上架",
		consts.ProductStateOffTheShelf: "已下架", //初次认证中
	}
	if len(list.Items) > 0 {
		rows := make([][]interface{}, 0, len(list.Items))
		for _, v := range list.Items {
			msg := ""
			if m, ok := stateMsg[model.ProductStateEnum(v.ProductStateId)]; ok {
				msg = m
			}
			rows = append(rows, []interface{}{
				v.ProductName,
				gvar.New(v.ProductQuantity).String(),
				gvar.New(v.ProductSaleNum).String(),
				gstr.JoinAny(array.Column(v.Groups, "GroupName"), "，"),
				gstr.JoinAny(array.Column(v.Tags, "TagName"), "，"),
				gstr.JoinAny(array.Column(v.Warehouses, "Name"), "，"),
				msg,
				gvar.New(v.CreatedAt).String(),
				gvar.New(v.UpdatedAt).String(),
			})
		}
		export.SetData(rows)
	}
	if err := export.DownloadData(ctx, sheetName, "product_list.xlsx"); err != nil {
		return err
	}

	return nil
}

// GetSkuList 商品搜索查询列表
func (s *sSellerProduct) GetSkuList(ctx context.Context, in *model.SellerSkuListInput) (out *model.SellerSkuListOutput, err error) {
	return NewSellerSkuListLogic(in).Do(ctx)
}

// GetSpuDetail 读取商品信息
func (s *sSellerProduct) GetSpuDetail(ctx context.Context, storeId uint, pid any) (detail *model.SellerSpuDetailOutput, err error) {
	detail = &model.SellerSpuDetailOutput{
		ProductIndex:  &model.SellerProductIndexVo{},
		ProductDetail: "",
		Skus:          make([]*model.SellerSkuDetailVo, 0, 10),
		ReleaseScope:  make([]*model.ProductReleaseScopeVo, 0),
		ScopeOpt:      "ALL",
		SkuSpec:       make([]*model.ISpecVo, 0),
		SpuTags:       make([]*entity.ProductTag, 0),
		Groups:        make([]*entity.ProductGroup, 0),
	}

	//索引表
	productIndex, errProductIndex := dao.ProductIndex.FindOne(ctx, &do.ProductIndexListInput{Where: do.ProductIndex{
		ProductId: pid,
		StoreId:   storeId,
	}})
	if errProductIndex != nil {
		return detail, errProductIndex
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

	if err := s.injectSkuDetailVoList(ctx, detail); err != nil {
		return detail, err
	}

	scope, errGetReleaseScope := s.GetReleaseScope(ctx, pid)
	if errGetReleaseScope != nil {
		return detail, errGetReleaseScope
	}
	if len(scope) > 0 {
		detail.ReleaseScope = scope
		detail.ScopeOpt = model.ScopeOptEnum(scope[0].ScopeOpt)
	}

	specMp, errGetSpuSpecVoMap := service.ProductSpec().GetSpuSpecMap(ctx, []uint64{productIndex.ProductId})
	if errGetSpuSpecVoMap != nil {
		return detail, errGetSpuSpecVoMap
	}
	if _, ok := specMp[productIndex.ProductId]; ok {
		detail.SkuSpec = specMp[productIndex.ProductId]
	}

	tagMp, errProductTag := service.ProductTag().GetTagMpByPid(ctx, []uint64{productIndex.ProductId})
	if errProductTag != nil {
		return detail, errProductTag
	}
	if _, ok := tagMp[productIndex.ProductId]; ok {
		detail.SpuTags = tagMp[productIndex.ProductId]
	}

	categoryMp, errCategory := service.ProductCategory().GetCategoryMp(ctx, []uint{productIndex.CategoryId})
	if errCategory != nil {
		return detail, errCategory
	}
	if category, ok := categoryMp[productIndex.CategoryId]; ok {
		detail.ProductIndex.CategoryName = category.CategoryName
	}

	groupMp, errGroup := service.ProductGroup().GetGroupMp(ctx, []uint64{productIndex.ProductId})
	if errGroup != nil {
		return detail, errGroup
	}
	if group, ok := groupMp[productIndex.ProductId]; ok {
		detail.Groups = group
	}
	return detail, nil
}

// GetSkuDetail 读取商品信息
func (s *sSellerProduct) injectSkuDetailVoList(ctx context.Context, in *model.SellerSpuDetailOutput) error {
	//SKU表
	q := &do.ProductItemListInput{
		Where: do.ProductItem{
			ProductId: in.ProductIndex.ProductId,
		},
	}
	q.WhereExt = append(q.WhereExt, &ml.WhereExt{
		Column: dao.ProductItem.Columns().ItemEnable,
		Val:    consts.ProductStateDelete,
		Symbol: ml.NE,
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

	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, itemIds)
	if errProductUnit != nil {
		return errProductUnit
	}

	specMp, errGetSkuSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, itemIds)
	if errGetSkuSpecVoMap != nil {
		return errGetSkuSpecVoMap
	}
	for _, item := range productItems {
		vo := &model.SellerSkuDetailVo{
			ProductItem: *item,
			SkuSpec:     make([]*model.ISpecVo, 0),
			ItemUnit:    make([]*model.ProductItemUnitVo, 0),
			Groups:      make([]*entity.ProductGroup, 0),
			MinorInfoVo: &model.SkuMinorInfo{
				ProductStateId:    model.ProductStateEnum(item.ItemEnable),
				FreightType:       model.FreightTypeEnum(item.FreightType),
				VerifyInventoryId: model.VerifyInventoryEnum(item.VerifyInventoryId),
				SellByDateUnit:    "d",
			},
		}

		if unit, ok := productUnits[item.ItemId]; ok {
			vo.ItemUnit = unit
		}
		if spec, ok := specMp[item.ItemId]; ok {
			vo.SkuSpec = spec
		}
		if item.MinorInfo != "" {
			if err := gconv.Scan(item.MinorInfo, &vo.MinorInfoVo); err != nil {
				return err
			}
			vo.MinorInfoVo.ProductStateId = model.ProductStateEnum(item.ItemEnable)
		}
		in.Skus = append(in.Skus, vo)
	}

	return nil
}

// GetSkuDetail 读取商品信息
func (s *sSellerProduct) injectSkuDetailVo(ctx context.Context, in *model.SellerSkuDetailOutput) error {
	productUnits, errProductUnit := service.ProductItemUnit().GetSkuUnitMap(ctx, []uint64{in.Sku.ItemId})
	if errProductUnit != nil {
		return errProductUnit
	}

	specMp, errGetSkuSpecVoMap := service.ProductSpec().GetSkuSpecMap(ctx, []uint64{in.Sku.ItemId})
	if errGetSkuSpecVoMap != nil {
		return errGetSkuSpecVoMap
	}

	if unit, ok := productUnits[in.Sku.ItemId]; ok {
		in.Sku.ItemUnit = unit
	}
	if spec, ok := specMp[in.Sku.ItemId]; ok {
		in.Sku.SkuSpec = spec
	}
	return nil
}

// GetSkuDetail 读取商品信息
func (s *sSellerProduct) GetSkuDetail(ctx context.Context, storeId uint, itemId any) (detail *model.SellerSkuDetailOutput, err error) {
	detail = &model.SellerSkuDetailOutput{
		ProductIndex: &model.SellerProductIndexVo{},
		Sku: &model.SellerSkuDetailVo{
			SkuSpec:  make([]*model.ISpecVo, 0),
			ItemUnit: make([]*model.ProductItemUnitVo, 0),
		},
		ReleaseScope: make([]*model.ProductReleaseScopeVo, 0),
		ScopeOpt:     "ALL",
	}

	//SKU表
	productItem, errProductItem := dao.ProductItem.FindOne(ctx, &do.ProductItemListInput{
		Where: do.ProductItem{
			ItemId: itemId, StoreId: storeId,
		},
	})

	if errProductItem != nil {
		return detail, errProductItem
	}
	if productItem == nil {
		return nil, gerror.NewCode(code.ProductNoExists)
	}
	detail.Sku.ProductItem = *productItem
	if err := s.injectSkuDetailVo(ctx, detail); err != nil {
		return nil, err
	}

	//索引表
	productIndex, errProductIndex := dao.ProductIndex.Get(ctx, detail.Sku.ProductId)
	if errProductIndex != nil {
		return detail, errProductIndex
	}
	if errScan := gconv.Scan(productIndex, &detail.ProductIndex); errScan != nil {
		return detail, errScan
	}

	scope, errGetReleaseScope := s.GetReleaseScope(ctx, productIndex.ProductId)
	if errGetReleaseScope != nil {
		return detail, errGetReleaseScope
	}
	detail.ReleaseScope = scope
	if len(scope) > 0 {
		detail.ScopeOpt = model.ScopeOptEnum(scope[0].ScopeOpt)
	}

	categoryMp, errCategory := service.ProductCategory().GetCategoryMp(ctx, []uint{productIndex.CategoryId})
	if errCategory != nil {
		return detail, errCategory
	}
	if category, ok := categoryMp[productIndex.CategoryId]; ok {
		detail.ProductIndex.CategoryName = category.CategoryName
	}

	return detail, nil
}

// GetReleaseScope 获取发布范围
func (s *sSellerProduct) GetReleaseScope(ctx context.Context, id any) ([]*model.ProductReleaseScopeVo, error) {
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
			TagId: scopeTag,
			//TagState: consts.TagStateEnable,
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

// EditSkuState 删除商品
func (s *sSellerProduct) EditSkuState(ctx context.Context, storeId uint, itemId uint64, productStateId model.ProductStateEnum) error {
	var productSaleTime *gtime.Time

	errTx := dao.ProductBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		productItem, errProductItem := dao.ProductItem.FindOne(ctx, &do.ProductItemListInput{
			Where: do.ProductItem{
				StoreId: storeId,
				ItemId:  itemId,
			},
		})
		if errProductItem != nil {
			return errProductItem
		}
		if productItem == nil {
			return gerror.NewCode(code.ProductNoExists)
		}

		switch productStateId {
		case consts.ProductStateNormal:
			productSaleTime = gtime.Now()
		case consts.ProductStateOffTheShelf:
			productSaleTime = gtime.Now().AddDate(10, 0, 0) // 待上架时间，此处添加了10年
		case consts.ProductStateIllegal:
			productSaleTime = gtime.Now().AddDate(10, 0, 0) // 待上架时间，此处添加了10年
		}

		_, errEditItem := dao.ProductItem.EditWhere(ctx,
			&do.ProductItemListInput{
				Where: do.ProductItem{ItemId: productItem.ItemId},
			},
			&do.ProductItem{ItemEnable: productStateId, SaleAt: productSaleTime},
		)
		if errEditItem != nil {
			return errEditItem
		}
		// 检查spu状态
		list, err := dao.ProductItem.Find(ctx, &do.ProductItemListInput{
			Where: do.ProductItem{
				StoreId:   storeId,
				ProductId: productItem.ProductId,
			},
		})
		if err != nil {
			return err
		}
		stateMp := make(map[model.ProductStateEnum]int, 10)
		for _, v := range list {
			stateMp[model.ProductStateEnum(v.ItemEnable)] = 1
		}
		up := &do.ProductIndex{ProductStateId: productStateId, SaleAt: productSaleTime}
		if _, ok := stateMp[consts.ProductStateNormal]; ok {
			up.ProductStateId = consts.ProductStateNormal
		} else {
			up.ProductStateId = consts.ProductStateOffTheShelf
		}

		_, errEditIndex := dao.ProductIndex.EditWhere(ctx,
			&do.ProductIndexListInput{
				Where: do.ProductIndex{ProductId: productItem.ProductId},
			},
			up,
		)
		if errEditIndex != nil {
			return errEditIndex
		}
		return nil
	})
	if errTx != nil {
		return errTx
	}

	return nil
}

// EditSpuState 批量编辑商品状态
func (s *sSellerProduct) EditSpuState(ctx context.Context, storeId uint, ids []uint64, productStateId model.ProductStateEnum) error {
	var productSaleTime *gtime.Time

	errTx := dao.ProductBase.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		productIndex, errProductIndex := dao.ProductIndex.Find(ctx, &do.ProductIndexListInput{
			Where: do.ProductIndex{
				StoreId:   storeId,
				ProductId: ids,
			},
		})
		if errProductIndex != nil {
			return errProductIndex
		}
		if len(productIndex) == 0 {
			return gerror.NewCode(code.ProductNoExists)
		}

		for _, p := range productIndex {
			switch productStateId {
			case consts.ProductStateNormal:
				productVerifyId := p.ProductVerifyId
				if productVerifyId == consts.PRODUCT_VERIFY_WAITING || productVerifyId == consts.PRODUCT_VERIFY_REFUSED {
					return gerror.Newf("商品编号: %d 尚未审核通过，无法上架！", p.ProductId)
				}

				productSaleTime = gtime.Now()
			case consts.ProductStateOffTheShelf:
				productSaleTime = gtime.Now().AddDate(10, 0, 0) // 待上架时间，此处添加了10年
			case consts.ProductStateIllegal:
				productSaleTime = gtime.Now().AddDate(10, 0, 0) // 待上架时间，此处添加了10年
			}

			_, errEditIndex := dao.ProductIndex.EditWhere(ctx,
				&do.ProductIndexListInput{
					Where: do.ProductIndex{ProductId: p.ProductId},
				},
				&do.ProductIndex{ProductStateId: productStateId, SaleAt: productSaleTime},
			)
			if errEditIndex != nil {
				return errEditIndex
			}

			_, errEditItem := dao.ProductItem.EditWhere(ctx,
				&do.ProductItemListInput{
					Where: do.ProductItem{ProductId: p.ProductId},
				},
				&do.ProductItem{ItemEnable: productStateId, SaleAt: productSaleTime},
			)
			if errEditItem != nil {
				return errEditItem
			}
		}
		return nil
	})
	if errTx != nil {
		return errTx
	}

	return nil
}

// EditStock 编辑库存
func (s *sSellerProduct) EditStock(ctx context.Context, input *model.ProductEditStockInput) error {
	errTX := dao.ProductItem.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return s.DoEditStock(ctx, input)
	})

	return errTX
}

// DoEditStock 编辑库存
func (s *sSellerProduct) DoEditStock(ctx context.Context, input *model.ProductEditStockInput) error {
	// 根据商品项ID获取商品项信息
	item, errProductItem := dao.ProductItem.Get(ctx, input.ItemId)
	if errProductItem != nil {
		return errProductItem
	}

	// 如果商品项信息不为空
	if item == nil {
		return gerror.New("商品不存在")
	}
	// 入库单
	now := gtime.Now()
	user := service.BizCtx().GetUser(ctx)
	stockBillId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeOut)
	stockId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeStock)

	stockBill := do.StockBill{
		StockBillId:         stockBillId,
		StoreId:             service.BizCtx().GetStoreId(ctx),
		OrderId:             stockId,
		BillTypeId:          input.BillTypeId,
		TransportTypeId:     nil,
		WarehouseId:         0,
		EmployeeId:          user.UserId,
		AdminId:             user.UserId,
		StockBillOtherMoney: 0,
		StockBillAmount:     0, // 订单金额
		StockBillSrcId:      nil,
		State:               nil,
		StateRemark:         nil,
		BillRemark:          nil,
		StockBillDate:       now,
		CreatedAt:           nil,
		UpdatedAt:           nil,
	}

	// 初始化库存流水项
	stockBillItem := do.StockBillItem{
		StockBillId:           stockBill.StockBillId,
		StoreId:               stockBill.StoreId,
		OrderId:               stockId,
		OrderItemId:           0,
		ProductId:             item.ProductId,
		ItemId:                input.ItemId,
		UnitId:                0,
		ItemName:              item.ItemName,
		BillItemQuantity:      input.ItemQuantity,
		BillItemUnitPrice:     item.ItemUnitPrice,
		BillItemSubtotal:      item.ItemUnitPrice * gconv.Float64(input.ItemQuantity),
		WarehouseId:           stockBill.WarehouseId,
		WarehouseItemQuantity: 0,
		BillTypeId:            stockBill.BillTypeId,
		TransportTypeId:       nil,
		CreatedAt:             nil,
		UpdatedAt:             nil,
	}
	stockBill.StockBillAmount = item.ItemUnitPrice * gconv.Float64(input.ItemQuantity)

	// 如果是入库操作
	if input.BillTypeId == consts.BillTypeIn {
		item.ItemQuantity += input.ItemQuantity
	} else { // 如果是出库操作
		if item.ItemQuantity < input.ItemQuantity {
			return gerror.NewCode(code.ProductGroupCreateFail, "库存不能小于0")
		}
		item.ItemQuantity -= input.ItemQuantity
	}
	if _, errStockBillItemAdd := dao.StockBillItem.Add(ctx, &stockBillItem); errStockBillItemAdd != nil {
		return errStockBillItemAdd
	}
	// 商品入库
	_, errInStock := dao.ProductItem.EditWhere(ctx, &do.ProductItemListInput{Where: do.ProductItem{
		ItemId: input.ItemId,
	}}, &do.ProductItem{
		ItemQuantity: item.ItemQuantity,
	})
	if errInStock != nil {
		return errInStock
	}

	if _, errStockBillAdd := dao.StockBill.Add(ctx, &stockBill); errStockBillAdd != nil {
		return errStockBillAdd
	}
	return nil
}

// GetSkuVoByIds 获取商品SKU试图
func (s *sSellerProduct) GetSkuVoByIds(ctx context.Context, itemIds []uint64) (out []*model.ProductItemForOrderVo, err error) {
	if len(itemIds) == 0 {
		return nil, nil
	}
	productItems, errProductItem := service.ProductItem().Gets(ctx, itemIds)
	if errProductItem != nil {
		return nil, errProductItem
	}
	return s.GetSkuVo(ctx, productItems)
}

// GetSkuVo 获取商品SKU试图
func (s *sSellerProduct) GetSkuVo(ctx context.Context, items []*entity.ProductItem) (out []*model.ProductItemForOrderVo, err error) {
	// 获取商品SKU基本信息
	var output []*model.ProductItemForOrderVo

	if len(items) == 0 {
		return nil, nil
	}
	itemIds := make([]uint64, 0, len(items))
	for i := range items {
		itemIds = append(itemIds, items[i].ItemId)
	}
	var productIds []uint64
	for i := range items {
		itVo := &model.ProductItemForOrderVo{
			CartSelect:    true,
			IsOos:         false,
			IsOnSale:      false,
			ItemVoucher:   0,
			ItemReduction: 0,
			WarehouseItem: make([]*entity.WarehouseItem, 0),
		}

		if errScan := gconv.Struct(items[i], itVo); errScan != nil {
			return nil, errScan
		}

		output = append(output, itVo)
		productIds = append(productIds, itVo.ProductId)
	}

	if len(productIds) == 0 {
		return output, nil
	}
	productBases, errProductBase := dao.ProductBase.Gets(ctx, productIds)
	if errProductBase != nil {
		return nil, errProductBase
	}
	productIndexes, errProductIndex := dao.ProductIndex.Gets(ctx, productIds)
	if errProductIndex != nil {
		return nil, errProductIndex
	}

	warehouseItemMp, errWarehouseItem := service.WarehouseItem().GetSkuWarehouseItemMp(ctx, itemIds)
	if errWarehouseItem != nil {
		return nil, errWarehouseItem
	}

	for i := range output {
		for m := range productBases {
			if productBases[m].ProductId == output[i].ProductId {
				output[i].ProductName = productBases[m].ProductName
				output[i].ProductTips = productBases[m].ProductTips
				output[i].ProductImage = productBases[m].ProductImage
				output[i].TransportTypeId = productBases[m].TransportTypeId
			}
		}

		for m := range productIndexes {
			if productIndexes[m].ProductId == output[i].ProductId {
				output[i].ProductTags = productIndexes[m].ProductTags
				output[i].ProductStateId = productIndexes[m].ProductStateId
				output[i].ProductInventoryLock = productIndexes[m].ProductInventoryLock
				output[i].KindId = productIndexes[m].KindId
			}
		}
		if warehouseItem, ok := warehouseItemMp[output[i].ItemId]; ok {
			output[i].WarehouseItem = warehouseItem
		}
		// 判断可用库存
		output[i].IsOnSale = service.ProductItem().IfOnSale(ctx, output[i])
	}

	return output, err
}

func (s *sSellerProduct) checkSingleActivity(ctx context.Context, activityTypeId uint) bool {

	if activityTypeId == consts.ACTIVITY_TYPE_GROUPBOOKING {
		activityId := gconv.Uint(g.RequestFromCtx(ctx).Get("activity_id"))

		return activityId != 0
	}

	return true
}

// DownloadTpl 下载Excel模板
func (s *sSellerProduct) DownloadTpl(ctx context.Context) error {
	return NewSellerSkuImportLogic().DownloadTpl(ctx)
}

func (s *sSellerProduct) DownloadErrReport(ctx context.Context, fileName string) error {
	return NewSellerSkuImportLogic().DownloadErrReport(ctx, fileName)
}

// ImportSpu 上传
func (s *sSellerProduct) ImportSpu(ctx context.Context) (*model.SellerImportOutput, error) {
	return NewSellerSkuImportLogic().ImportSpu(ctx)
}

// AddSpuSpec 添加商品规格名称
func (s *sSellerProduct) AddSpuSpec(ctx context.Context, in *model.SpuSpecAddInput) error {
	return NewAddSkuAndSpecLogic(in).Do(ctx)
}

// EditSpec 修改商品规格名称
func (s *sSellerProduct) EditSpec(ctx context.Context, in *model.SpuSpecEditInput) error {
	errTx := dao.ProductSpec.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if g.IsEmpty(in.Spec.Key) {
			return errors.New("数据错误")
		}
		if in.Spec.Key != in.Spec.Name {
			nSpec, errSpec := dao.ProductSpec.Count(ctx, &do.ProductSpecListInput{
				Where: do.ProductSpec{ProductId: in.ProductId, SpecName: in.Spec.Name},
			})
			if errSpec != nil {
				return errSpec
			}
			if nSpec > 0 {
				return errors.New("规格名称重复")
			}
		}

		newNameMp := make(map[string]bool, len(in.SpecItems))
		for _, v := range in.SpecItems {
			if g.IsEmpty(v.Key) {
				return errors.New("数据错误")
			}
			if _, ok := newNameMp[v.Name]; ok {
				return errors.New("规格名称重复")
			} else {
				newNameMp[v.Name] = true
			}
		}
		oldSpec, errSpec2 := dao.ProductSpec.FindOne(ctx, &do.ProductSpecListInput{
			Where: do.ProductSpec{ProductId: in.ProductId, SpecName: in.Spec.Key},
		})
		if errSpec2 != nil {
			return errSpec2
		}

		// 更新规格名
		if in.Spec.Key != in.Spec.Name {
			_, errProductSpec := dao.ProductSpec.EditWhere(ctx, &do.ProductSpecListInput{
				Where: do.ProductSpec{ProductId: in.ProductId, SpecName: in.Spec.Key},
			}, &do.ProductSpec{SpecName: in.Spec.Name})
			if errProductSpec != nil {
				return errProductSpec
			}
		}
		for _, v := range in.SpecItems {
			if v.Key == v.Name {
				continue
			}
			_, errProductSpec := dao.ProductSpecItem.EditWhere(ctx, &do.ProductSpecItemListInput{
				Where: do.ProductSpecItem{
					ProductId: in.ProductId, SpecId: oldSpec.SpecId, SpecItemName: v.Key,
				},
			}, &do.ProductSpecItem{SpecItemName: v.Name})
			if errProductSpec != nil {
				return errProductSpec
			}
		}

		return nil
	})

	return errTx
}

// EditUnitName 修改商品单位名称接口
func (s *sSellerProduct) EditUnitName(ctx context.Context, in *model.SpuUnitEditInput) error {
	errTx := dao.ProductSpec.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		q := &do.ProductItemUnitListInput{Where: do.ProductItemUnit{ProductId: in.ProductId}}
		items, errItems := dao.ProductItemUnit.Find(ctx, q)
		if errItems != nil {
			return errItems
		}
		nameMp := make(map[string]string)
		for _, v := range in.Unit {
			isExists := false
			for _, item := range items {
				if v.UnitId != item.UnitId {
					continue
				}
				isExists = true
				if item.UnitName == v.UnitName {
					continue
				}
				if _, ok := nameMp[item.UnitName]; !ok {
					nameMp[item.UnitName] = v.UnitName
				} else {
					if nameMp[item.UnitName] != v.UnitName {
						return errors.New("单位名称错误")
					}
				}
			}
			if !isExists {
				return errors.New("单位不存在")
			}
		}
		for _, newUnitName := range nameMp {
			for _, item := range items {
				if _, ok := nameMp[item.UnitName]; ok {
					continue
				}
				if item.UnitName == newUnitName {
					return errors.New("单位名称重复")
				}
			}
		}

		nameUnitIdsMp := make(map[string][]int64)

		for _, item := range items {
			if _, ok1 := nameUnitIdsMp[item.UnitName]; !ok1 {
				nameUnitIdsMp[item.UnitName] = make([]int64, 0)
			}
			nameUnitIdsMp[item.UnitName] = append(nameUnitIdsMp[item.UnitName], item.UnitId)
		}
		for oldName, newName := range nameMp {
			_, errProductSpec := dao.ProductItemUnit.EditWhere(ctx, &do.ProductItemUnitListInput{
				Where: do.ProductItemUnit{
					ProductId: in.ProductId, UnitName: oldName, UnitId: nameUnitIdsMp[oldName],
				},
			}, &do.ProductItemUnit{UnitName: newName})
			if errProductSpec != nil {
				return errProductSpec
			}
		}
		return nil
	})

	return errTx
}
