package service

import (
	"context"

	"yinglianai.com/api/pt"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
)

type (
	IBuyerProduct interface {
		// GetListByBuyer 同行视角
		GetListByBuyer(ctx context.Context, in *model.BuyerProductBuyerListInput) (out *model.BuyerProductBuyerListOutput, err error)
		// GetListBySeller 供应商视角
		GetListBySeller(ctx context.Context, in *model.BuyerProductSellerListInput) (out *model.BuyerProductSellerListOutput, err error)
		// SearchSuggestion 商品搜索建议
		SearchSuggestion(ctx context.Context, in *model.SearchSuggestionInput) (out []*model.SearchSuggestion, err error)
		// GetSpuList 商品搜索查询列表
		GetSpuList(ctx context.Context, in *model.BuyerSpuListInput) (out *model.BuyerSpuListOutput, err error)
		// GetSpuDetail 读取商品信息
		GetSpuDetail(ctx context.Context, pid any) (productData *model.BuyerSpuDetailOutput, err error)
	}
	ISellerProduct interface {
		AddProduct(ctx context.Context, in *model.AddProductParams) (productId uint64, err error)
		EditProduct(ctx context.Context, in *model.AddProductParams) (productId uint64, err error)
		// EditSkuState 删除商品
		EditSkuState(ctx context.Context, storeId uint, itemId uint64, productStateId model.ProductStateEnum) error
		// EditSpuState 批量编辑商品状态
		EditSpuState(ctx context.Context, storeId uint, ids []uint64, productStateId model.ProductStateEnum) error
		// EditStock 编辑库存
		EditStock(ctx context.Context, input *model.ProductEditStockInput) error
		// DoEditStock 编辑库存
		DoEditStock(ctx context.Context, input *model.ProductEditStockInput) error
		// GetSpuList 商品搜索查询列表
		GetSpuList(ctx context.Context, in *model.SellerSpuListInput) (out *model.SellerSpuListOutput, err error)
		// ExportSpuList 分页读取
		ExportSpuList(ctx context.Context, in *model.SellerSpuListInput) error
		// GetSpuDetail 读取商品信息
		GetSpuDetail(ctx context.Context, storeId uint, pid any) (productData *model.SellerSpuDetailOutput, err error)
		// GetSkuList 商品搜索查询列表
		GetSkuList(ctx context.Context, in *model.SellerSkuListInput) (out *model.SellerSkuListOutput, err error)
		// GetSkuDetail 读取商品信息
		GetSkuDetail(ctx context.Context, storeId uint, itemId any) (productData *model.SellerSkuDetailOutput, err error)
		// GetSkuVo 读取商品信息
		GetSkuVo(ctx context.Context, items []*entity.ProductItem) (out []*model.ProductItemForOrderVo, err error)
		// GetSkuVoByIds 获取商品SKU试图
		GetSkuVoByIds(ctx context.Context, itemIds []uint64) (out []*model.ProductItemForOrderVo, err error)
		// DownloadTpl 下载Excel模板
		DownloadTpl(ctx context.Context) error
		DownloadErrReport(ctx context.Context, fileName string) error
		// ImportSpu 上传
		ImportSpu(ctx context.Context) (*model.SellerImportOutput, error)
		// AddSpuSpec 添加商品规格名称
		AddSpuSpec(ctx context.Context, in *model.SpuSpecAddInput) error
		// EditSpec 修改商品规格名称
		EditSpec(ctx context.Context, in *model.SpuSpecEditInput) error
		// EditUnitName 修改商品单位名称接口
		EditUnitName(ctx context.Context, in *model.SpuUnitEditInput) error
	}
	IProductBase interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductBaseListInput) (out []*entity.ProductBase, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductBaseListInput) (out *do.ProductBaseListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductBase) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductBase) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetAttr 获取属性
		GetAttr(ctx context.Context, id any) (out *model.ProductAttrOutput, err error)
		// GetPtUniqId 获取商品属性索引
		GetPtUniqId(ctx context.Context, productId any) (out map[string]*model.PtUniqId, err error)
	}
	IProductIndex interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductIndexListInput) (out []*entity.ProductIndex, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductIndexListInput) (out *do.ProductIndexListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductIndex) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductIndex) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// ListItem 读取SKU商品  @废弃
		ListItem(ctx context.Context, req *pt.ItemListReq) (out *model.ItemListOutput, err error)
	}
	IProductItem interface {
		// Get 读取SKU
		Get(ctx context.Context, id any) (out *entity.ProductItem, err error)
		// Gets 读取多条SKU
		Gets(ctx context.Context, id any) (list []*entity.ProductItem, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductItemListInput) (out []*entity.ProductItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductItemListInput) (out *do.ProductItemListOutput, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductItem) (affected int64, err error)
		// LockSkuStock 锁库存
		LockSkuStock(ctx context.Context, itemId uint64, cartQuantity float64) (affected int64, err error)
		// ReleaseSkuStock 锁库存
		ReleaseSkuStock(ctx context.Context, itemId uint64, releaseQuantity float64) (affected int64, err error)
		// SkuPicking sku出库
		SkuPicking(ctx context.Context, itemId uint64, quantity float64) error
		// IncreaseSkuStock sku入库
		IncreaseSkuStock(ctx context.Context, itemId uint64, quantity float64) (affected int64, err error)
		// ListItemKey 分页读取  @废弃
		ListItemKey(ctx context.Context, req *pt.ItemListReq) (out *do.ItemListKeyOutput, err error)
		// IfOnSale 函数判断商品是否在售
		IfOnSale(ctx context.Context, item *model.ProductItemForOrderVo) bool
		// DealReleaseScopeForBuyer 对批量SKU进行检查，如果不可见，则剔除并返回
		DealReleaseScopeForBuyer(ctx context.Context, productIds []int64, buyerStoreId uint) (map[int64]bool, error)

		// GenPtSeq 生成商品编码
		GenPtSeq(ctx context.Context, num int) ([]string, error)
		// CheckPtSeq 检查商品编码
		CheckPtSeq(ctx context.Context, storeId uint, seq []string) (map[string]int, error)
		// GenBarcodeSeq 生成条码编号
		GenBarcodeSeq(ctx context.Context, storeId uint) (string, error)
	}
	IProductCategory interface {
		// Get 读取商品分类
		Get(ctx context.Context, id any) (out *entity.ProductCategory, err error)
		// Gets 读取多条记录模式
		Gets(ctx context.Context, id any) (list []*entity.ProductCategory, err error)
		// Find 分页读取
		Find(ctx context.Context, in *do.ProductCategoryListInput) (list []*entity.ProductCategory, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductCategoryListInput) (out *do.ProductCategoryListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductCategory) (out int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductCategory) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetTree 查询数据
		GetTree(ctx context.Context, in *do.ProductCategoryListInput, pid uint) (out []*model.CategoryTreeNode, err error)
		// GetCategoryLeafs 读取下级分类叶节点分类编号
		GetCategoryLeafs(ctx context.Context, pid uint) (out *[]uint, err error)
		// GetParentCategory 根据 ID 查询所有父级（包含自身）
		GetParentCategory(ctx context.Context, categoryId uint) (output []*entity.ProductCategory, err error)
		// TraverseTreeAndGetIds 遍历树形结构，将所有节点的 ID 放入数组中
		TraverseTreeAndGetIds(ctx context.Context, root []*model.CategoryTreeNode, ids *[]uint)
		// GetSearchFilter 分类过滤搜索选项
		GetSearchFilter(ctx context.Context, categoryId uint) (output *pt.BuyerPtSearchFilterRes, err error)
		// GetCategoryMp 获取分类map
		GetCategoryMp(ctx context.Context, categoryId []uint) (map[uint]*entity.ProductCategory, error)
	}
	IProductGroup interface {
		// Get 读取商品分类
		Get(ctx context.Context, id any) (out *entity.ProductGroup, err error)
		// Gets 读取多条记录模式
		Gets(ctx context.Context, id any) (list []*entity.ProductGroup, err error)
		// Find 分页读取
		Find(ctx context.Context, in *do.ProductGroupListInput) (list []*entity.ProductGroup, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductGroupListInput) (out *do.ProductGroupListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *entity.ProductGroup) (out int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *entity.ProductGroup) (affected int64, err error)
		// EditState 编辑状态
		EditState(ctx context.Context, id int64, enable bool) error
		// EditSort 编辑排序
		EditSort(ctx context.Context, id int64, sort int) error
		// EditUpSort 上移
		EditUpSort(ctx context.Context, id int64) error
		// EditDownSort 下移
		EditDownSort(ctx context.Context, id int64) error
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id []int64) error
		// GetTree 查询数据
		GetTree(ctx context.Context, in *model.GroupTreeInput, pid int64) (out []*model.GroupTreeNode, err error)
		// GetGroupLeafs 读取下级分类叶节点分类编号
		GetGroupLeafs(ctx context.Context, pid int64) (out *[]int64, err error)
		// GetGroupLeafsForBuyer 读取下级分类叶节点分类编号
		GetGroupLeafsForBuyer(ctx context.Context, in *model.GroupTreeInputForBuyer) (out *[]int64, err error)
		// GetParentGroup 根据 ID 查询所有父级（包含自身）
		GetParentGroup(ctx context.Context, groupId int64) (output []*entity.ProductGroup, err error)
		// TraverseTreeAndGetIds 遍历树形结构，将所有节点的 ID 放入数组中
		TraverseTreeAndGetIds(ctx context.Context, root []*model.GroupTreeNode, ids *[]int64)
		// GetDefaultGroup 获取默认分组
		GetDefaultGroup(ctx context.Context, storeId uint) (*entity.ProductGroup, error)
		// AddDefaultGroup 添加默认分组
		AddDefaultGroup(ctx context.Context, storeId uint) error
		// GetGroupMp 获取分组
		GetGroupMp(ctx context.Context, productIds []uint64) (map[uint64][]*entity.ProductGroup, error)
		// GetProductGroupRootMp 获取根节点分组Id的Map
		GetProductGroupRootMp(root []*model.GroupTreeNode, groupIds []int64) (outMap map[int64]int64, err error)
		// GetProductGroupLevel2Tree 二级节点及其子节点，适用于用户自定义商品分组
		GetProductGroupLevel2Tree(root []*model.GroupTreeNode) (out []*model.GroupTreeNode, err error)
	}
	IProductTag interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductTagListInput) (out []*entity.ProductTag, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductTagListInput) (out *do.ProductTagListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductTag) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductTag) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// Enable 启用/禁用
		Enable(ctx context.Context, id any, enable bool) error
		// GetTagMpByPid 根据商品id获取标签
		GetTagMpByPid(ctx context.Context, productIds []uint64) (map[uint64][]*entity.ProductTag, error)
		// GetSelectList 规格列表
		GetSelectList(ctx context.Context, in *model.SellerPtTagInput) ([]*entity.ProductTag, error)
		// GetListForSeller 规格列表
		GetListForSeller(ctx context.Context, in *model.SellerPtTagInput) (*model.SellerPtTagOutput, error)
		// GetListForBuyer Tag列表
		GetListForBuyer(ctx context.Context, in *model.BuyerPtTagInput) (*model.BuyerPtTagOutput, error)
	}
	IProductComment interface {
		// Find 查询数据
		Find(ctx context.Context, in *model.ProductCommentListInput) (out []*entity.ProductComment, err error)
		// List 分页读取
		List(ctx context.Context, in *model.ProductCommentListInput) (out *model.ProductCommentListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductComment) (lastInsertId int64, err error)
		// BatchSave 新增
		BatchSave(ctx context.Context, in []*do.ProductComment) (err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductComment) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetList
		GetList(ctx context.Context, productCommentListReq *model.ProductCommentListInput) (productCommentPage *model.ProductCommentListOutput, err error)
	}
	IProductAssistItem interface {
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductAssistItemListInput) (out []*entity.ProductAssistItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductAssistItemListInput) (out *do.ProductAssistItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductAssistItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductAssistItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		UpdateAssist(ctx context.Context, assistId interface{}) (flag bool, err error)
	}
	IProductAssist interface {
		// Get 读取属性
		Get(ctx context.Context, id any) (out *entity.ProductAssist, err error)
		// Gets 读取多条属性
		Gets(ctx context.Context, id any) (list []*entity.ProductAssist, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductAssistListInput) (out []*entity.ProductAssist, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductAssistListInput) (out *do.ProductAssistListOutput, err error)
		Tree(ctx context.Context) (out []*model.ProductAssistTreeVo, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductAssist) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductAssist) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
		// GetAssists 获取商品辅助属性
		GetAssists(ctx context.Context, assistIds string) (out []*model.ProductAssistOutput, err error)
	}
	IProductBrand interface {
		// Get 读取品牌
		Get(ctx context.Context, id any) (out *entity.ProductBrand, err error)
		// Gets 读取多条品牌
		Gets(ctx context.Context, id any) (list []*entity.ProductBrand, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductBrandListInput) (out []*entity.ProductBrand, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductBrandListInput) (out *do.ProductBrandListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductBrand) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductBrand) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IProductSpec interface {
		// Get 读取规格
		Get(ctx context.Context, id any) (out *entity.ProductSpec, err error)
		// Gets 读取多条规格
		Gets(ctx context.Context, id any) (list []*entity.ProductSpec, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductSpecListInput) (out []*entity.ProductSpec, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductSpecListInput) (out *do.ProductSpecListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductSpec) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductSpec) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// GetListForSeller 规格列表
		GetListForSeller(ctx context.Context, in *model.SellerPtSpecInput) (*model.SellerPtSpecOutput, error)

		GetSpuSpecMap(ctx context.Context, productIds []uint64) (map[uint64][]*model.ISpecVo, error)
		GetSkuSpecMap(ctx context.Context, itemIds []uint64) (map[uint64][]*model.ISpecVo, error)
		GetSkuSpecString(in []*model.ISpecVo) string
	}
	IProductSpecItem interface {
		// Get 读取类型
		Get(ctx context.Context, id any) (out *entity.ProductSpecItem, err error)
		// Gets 读取多条类型
		Gets(ctx context.Context, id any) (list []*entity.ProductSpecItem, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductSpecItemListInput) (out []*entity.ProductSpecItem, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductSpecItemListInput) (out *do.ProductSpecItemListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductSpecItem) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductSpecItem) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any, storeId uint) (affected int64, err error)

		// GetListForSeller 规格列表
		GetListForSeller(ctx context.Context, in *model.SellerPtSpecItemInput) (*model.SellerPtSpecItemOutput, error)
		// GetSelectListForSeller 规格列表
		GetSelectListForSeller(ctx context.Context, in *model.SellerPtSpecItemInput) ([]*entity.ProductSpecItem, error)
	}
	IProductType interface {
		// 读取类型
		Get(ctx context.Context, id any) (out *entity.ProductType, err error)
		// 读取多条类型
		Gets(ctx context.Context, id any) (list []*entity.ProductType, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductTypeListInput) (out []*entity.ProductType, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductTypeListInput) (out *do.ProductTypeListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductType) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductType) (affected int64, err error)
		// Update
		UpdateAssistIds(ctx context.Context, typeId interface{}) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)
	}
	IProductUnit interface {
		// Get 读取类型
		Get(ctx context.Context, id any) (out *entity.ProductUnit, err error)
		// Gets 读取多条类型
		Gets(ctx context.Context, id any) (list []*entity.ProductUnit, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductUnitListInput) (out []*entity.ProductUnit, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductUnitListInput) (out *do.ProductUnitListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductUnit) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductUnit) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any, storeId uint) (affected int64, err error)
		// Enable 启用/禁用
		Enable(ctx context.Context, id any, enable bool) error

		// GetSelectList 单位列表
		GetSelectList(ctx context.Context, in *model.SellerPtUnitInput) ([]*entity.ProductUnit, error)
		GetSkuUnitMap(ctx context.Context, unitIds []int64) (map[int64]*model.UnitVo, error)
		// GetListForSeller 规格列表
		GetListForSeller(ctx context.Context, in *model.SellerPtUnitInput) (*model.SellerPtUnitOutput, error)
	}

	IProductItemUnit interface {
		// Get 读取类型
		Get(ctx context.Context, id any) (out *entity.ProductItemUnit, err error)
		// Gets 读取多条类型
		Gets(ctx context.Context, id any) (list []*entity.ProductItemUnit, err error)
		// Find 查询数据
		Find(ctx context.Context, in *do.ProductItemUnitListInput) (out []*entity.ProductItemUnit, err error)
		// List 分页读取
		List(ctx context.Context, in *do.ProductItemUnitListInput) (out *do.ProductItemUnitListOutput, err error)
		// Add 新增
		Add(ctx context.Context, in *do.ProductItemUnit) (lastInsertId int64, err error)
		// Edit 编辑
		Edit(ctx context.Context, in *do.ProductItemUnit) (affected int64, err error)
		// Remove 删除多条记录模式
		Remove(ctx context.Context, id any) (affected int64, err error)

		// GetSkuUnitMap 获取商品单位
		GetSkuUnitMap(ctx context.Context, itemIds []uint64) (map[uint64][]*model.ProductItemUnitVo, error)

		// GetSkuUnitRate 获取商品单位转化关系
		GetSkuUnitRate(ctx context.Context, itemId uint64, unitId int64) (float64, error)
		// GetSkuUnitRateMp 获取商品单位转化关系
		GetSkuUnitRateMp(ctx context.Context, itemId []uint64) (map[uint64]map[int64]float64, error)

		// GetSkuUnitMapForBuyer 获取商品单位
		GetSkuUnitMapForBuyer(ctx context.Context, itemIds []uint64) (map[uint64][]*model.BuyerProductItemUnitVo, error)
		GetSkuUnitDefault(in []*model.ProductItemUnitVo) *model.ProductItemUnitVo
		GetSkuUnitName(in []*model.ProductItemUnitVo, itemId uint64) string
		GetSkuUnitSecond(in []*model.ProductItemUnitVo) *model.ProductItemUnitVo
		GetSkuUnitThird(in []*model.ProductItemUnitVo) *model.ProductItemUnitVo
		GetSkuUnitFormatString(in []*model.ProductItemUnitVo, quantity float64) string
	}
)

var (
	localBuyerProduct      IBuyerProduct
	localSellerProduct     ISellerProduct
	localProductAssist     IProductAssist
	localProductBrand      IProductBrand
	localProductSpecItem   IProductSpecItem
	localProductType       IProductType
	localProductSpec       IProductSpec
	localProductTag        IProductTag
	localProductComment    IProductComment
	localProductAssistItem IProductAssistItem
	localProductBase       IProductBase
	localProductCategory   IProductCategory
	localProductGroup      IProductGroup
	localProductIndex      IProductIndex
	localProductItem       IProductItem
	localProductItemUnit   IProductItemUnit
	localProductUnit       IProductUnit
)

func BuyerProduct() IBuyerProduct {
	if localBuyerProduct == nil {
		panic("implement not found for interface IBuyerProduct, forgot register?")
	}
	return localBuyerProduct
}

func RegisterBuyerProduct(i IBuyerProduct) {
	localBuyerProduct = i
}

func SellerProduct() ISellerProduct {
	if localSellerProduct == nil {
		panic("implement not found for interface ISellerProduct, forgot register?")
	}
	return localSellerProduct
}

func RegisterSellerProduct(i ISellerProduct) {
	localSellerProduct = i
}
func ProductSpecItem() IProductSpecItem {
	if localProductSpecItem == nil {
		panic("implement not found for interface IProductSpecItem, forgot register?")
	}
	return localProductSpecItem
}

func RegisterProductSpecItem(i IProductSpecItem) {
	localProductSpecItem = i
}

func ProductType() IProductType {
	if localProductType == nil {
		panic("implement not found for interface IProductType, forgot register?")
	}
	return localProductType
}

func RegisterProductType(i IProductType) {
	localProductType = i
}

func ProductAssist() IProductAssist {
	if localProductAssist == nil {
		panic("implement not found for interface IProductAssist, forgot register?")
	}
	return localProductAssist
}

func RegisterProductAssist(i IProductAssist) {
	localProductAssist = i
}

func ProductBrand() IProductBrand {
	if localProductBrand == nil {
		panic("implement not found for interface IProductBrand, forgot register?")
	}
	return localProductBrand
}

func RegisterProductBrand(i IProductBrand) {
	localProductBrand = i
}

func ProductCategory() IProductCategory {
	if localProductCategory == nil {
		panic("implement not found for interface IProductCategory, forgot register?")
	}
	return localProductCategory
}

func RegisterProductCategory(i IProductCategory) {
	localProductCategory = i
}

func ProductGroup() IProductGroup {
	if localProductGroup == nil {
		panic("implement not found for interface IProductGroup, forgot register?")
	}
	return localProductGroup
}

func RegisterProductGroup(i IProductGroup) {
	localProductGroup = i
}
func ProductIndex() IProductIndex {
	if localProductIndex == nil {
		panic("implement not found for interface IProductIndex, forgot register?")
	}
	return localProductIndex
}

func RegisterProductIndex(i IProductIndex) {
	localProductIndex = i
}

func ProductItem() IProductItem {
	if localProductItem == nil {
		panic("implement not found for interface IProductItem, forgot register?")
	}
	return localProductItem
}

func RegisterProductItem(i IProductItem) {
	localProductItem = i
}

func ProductSpec() IProductSpec {
	if localProductSpec == nil {
		panic("implement not found for interface IProductSpec, forgot register?")
	}
	return localProductSpec
}

func RegisterProductSpec(i IProductSpec) {
	localProductSpec = i
}

func ProductTag() IProductTag {
	if localProductTag == nil {
		panic("implement not found for interface IProductTag, forgot register?")
	}
	return localProductTag
}

func RegisterProductTag(i IProductTag) {
	localProductTag = i
}

func ProductComment() IProductComment {
	if localProductComment == nil {
		panic("implement not found for interface IProductComment, forgot register?")
	}
	return localProductComment
}

func RegisterProductComment(i IProductComment) {
	localProductComment = i
}

func ProductAssistItem() IProductAssistItem {
	if localProductAssistItem == nil {
		panic("implement not found for interface IProductAssistItem, forgot register?")
	}
	return localProductAssistItem
}

func RegisterProductAssistItem(i IProductAssistItem) {
	localProductAssistItem = i
}

func ProductBase() IProductBase {
	if localProductBase == nil {
		panic("implement not found for interface IProductBase, forgot register?")
	}
	return localProductBase
}

func RegisterProductBase(i IProductBase) {
	localProductBase = i
}

func ProductUnit() IProductUnit {
	if localProductUnit == nil {
		panic("implement not found for interface IProductUnit, forgot register?")
	}
	return localProductUnit
}

func RegisterProductUnit(i IProductUnit) {
	localProductUnit = i
}

func ProductItemUnit() IProductItemUnit {
	if localProductItemUnit == nil {
		panic("implement not found for interface IProductItemUnit, forgot register?")
	}
	return localProductItemUnit
}

func RegisterProductItemUnit(i IProductItemUnit) {
	localProductItemUnit = i
}
