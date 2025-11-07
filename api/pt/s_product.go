package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品添加
// ---------------------------------------------------------------------------------------------------------------------

type SellerProductSaveRes struct {
	ProductId interface{} `json:"product_id"   dc:"商品信息"`
}
type SellerProductAddReq struct {
	g.Meta `path:"/pt/spu/add" tags:"商品管理" method:"post" summary:"商品添加接口" auth:"res:SellerProduct:c"`

	model.AddProductInput
}

type SellerProductEditReq struct {
	g.Meta `path:"/pt/spu/edit" tags:"商品管理" method:"post" summary:"商品编辑接口" auth:"res:SellerProduct:c"`

	model.AddProductInput
}

// ---------------------------------------------------------------------------------------------------------------------
// 修改商品规格
// ---------------------------------------------------------------------------------------------------------------------

type SellerProductSkuAddReq struct {
	g.Meta `path:"/pt/spu/spec/add" tags:"商品管理" method:"post" summary:"商品SKU添加接口" auth:"res:SellerProduct:c"`

	model.SpuSpecAddInput
}

type SellerSpuSpecEditReq struct {
	g.Meta `path:"/pt/spu/spec/edit" tags:"商品管理" method:"post" summary:"商品规格修改接口" auth:"res:SellerProduct:u"`

	model.SpuSpecEditInput
}

type SellerSpuUnitEditReq struct {
	g.Meta `path:"/pt/spu/unit/edit" tags:"商品管理" method:"post" summary:"修改商品单位名称接口" auth:"res:SellerProduct:u"`

	model.SpuUnitEditInput
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerSpuListParams struct {
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"updated_at"         v:"required|in:updated_at"            dc:"排序字段" `

	model.TimeRange
	Search       string   `json:"search"         v:"y_search"`                            // 搜索
	CategoryId   []uint   `json:"category_id"  `                                          // 商品分类
	GroupId      []uint   `json:"group_id"  `                                             // 商品分组
	WarehouseId  []uint   `json:"warehouse_id"  `                                         // 所属仓库
	ProductTagId []uint   `json:"product_tag_id"`                                         // 商品标签
	ProductId    []uint64 `json:"product_id"  `                                           // 商品分类
	Tag          string   `json:"tag"  d:""      v:"in:InSale,Discount,OffShelf,SoldOut"` // 商品标签
	IsContainSku bool     `json:"is_contain_sku"`
	OtherFlag    []string `json:"other_flag"`
}

type SellerSpuListReq struct {
	g.Meta `path:"/pt/spu/list" tags:"商品管理" method:"get" summary:"商品列表接口" auth:"res:SellerProduct:r"`

	SellerSpuListParams
}

type SellerSpuListRes model.SellerSpuListOutput

type SellerSpuExportReq struct {
	g.Meta `path:"/pt/spu/export" tags:"商品管理" method:"get" summary:"商品列表接口" auth:"res:SellerProduct:r"`

	SellerSpuListParams
}
type SellerSpuExportRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 商品详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerSpuDetailReq struct {
	g.Meta `path:"/pt/spu/getProductDetail" tags:"商品管理" method:"get" summary:"商品信息接口" auth:"res:SellerProduct:r"`

	ProductId uint64 `json:"product_id"          v:"required#请输入商品编号"` // 产品编号

}

type SellerSpuDetailRes model.SellerSpuDetailOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerSkuListReq struct {
	g.Meta `path:"/pt/sku/list" tags:"商品管理" method:"get" summary:"商品列表接口" auth:"res:SellerProduct:r"`
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"updated_at"         v:"required|in:updated_at,item_name"            dc:"排序字段" `
	model.TimeRange

	Search     string   `json:"search"         v:"y_search"`                                        // 搜索
	CategoryId []uint   `json:"category_id"  `                                                      // 商品分类
	ItemId     []uint64 `json:"item_id"  `                                                          // 商品分类
	Tag        string   `json:"tag"  d:"InSale"   v:"required|in:InSale,Discount,OffShelf,SoldOut"` // 商品标签
	// 用于创建订单时，展示库存和客户价格
	WarehouseId     uint64 `json:"warehouse_id"`      // 仓库ID， 也用于库存盘点的商品SKU过滤
	IsShowWarehouse bool   `json:"is_show_warehouse"` // 是否展示仓库库存，true 必须指定仓库ID
	BuyerStoreId    uint   `json:"buyer_store_id"`    // 客户ID
	IsShowDiscount  bool   `json:"is_show_discount"`  // 是否展示折扣价，true 必须指定客户ID
}

type SellerSkuListRes model.SellerSkuListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerSkuDetailReq struct {
	g.Meta `path:"/pt/sku/getProductDetail" tags:"商品管理" method:"get" summary:"商品信息接口" auth:"res:SellerProduct:r"`

	ItemId uint64 `json:"item_id"   v:"required#请输入商品编号"` // 产品编号

}

type SellerSkuDetailRes model.SellerSkuDetailOutput

// ---------------------------------------------------------------------------------------------------------------------
// 商品管理：状态
// ---------------------------------------------------------------------------------------------------------------------

type SellerSkuEditStateReq struct {
	g.Meta `path:"/pt/sku/editState" tags:"商品管理" method:"post" summary:"修改商品状态" auth:"res:SellerProduct:d"`

	ItemId         uint64                 `json:"item_id"       v:"required#请输入商品编号"`                                   // 产品编号
	ProductStateId model.ProductStateEnum `json:"product_state_id"  v:"required|in:1001,1002,1003,1000#请输入商品状态|商品状态不对"` // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
}

type SellerSkuEditStateRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品管理：状态
// ---------------------------------------------------------------------------------------------------------------------

type SellerSpuEditStateReq struct {
	g.Meta `path:"/pt/spu/batchEditState" tags:"商品管理" method:"post" summary:"批量修改商品状态" auth:"res:SellerProduct:u"`

	ProductIds     []uint64               `json:"product_ids"       v:"required#请输入商品编号"`                               // 产品编号
	ProductStateId model.ProductStateEnum `json:"product_state_id"  v:"required|in:1001,1002,1003,1000#请输入商品状态|商品状态不对"` // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
}
type SellerSpuEditStateRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 商品管理：库存
// ---------------------------------------------------------------------------------------------------------------------

type SellerSkuEditStockReq struct {
	g.Meta `path:"/pt/sku/editStock" tags:"商品管理" method:"post" summary:"批量修改商品状态" auth:"res:SellerProduct:u"`

	ItemId       uint64 `json:"item_id"        v:"required#请输入商品编号"`        // SKU编号
	ItemQuantity uint   `json:"item_quantity"  v:"required|min:1##请输入商品库存"` // 商品库存
}
type SellerSkuEditStockRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：下载模板
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtTplReq struct {
	g.Meta `path:"/pt/spu/tpl" tags:"商品管理" method:"get" summary:"下载模板接口" auth:"res:SellerProduct:r"`
}

type SellerPtTplRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：下载错误报告
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtImportErrReportReq struct {
	g.Meta `path:"/pt/spu/errReport" tags:"商品管理" method:"get" summary:"下载错误报告" auth:"res:SellerProduct:r"`

	FileName string `json:"file_name" v:"required#请输入文件名"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理：导入
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtImportExcelReq struct {
	g.Meta `path:"/pt/spu/import" tags:"商品管理" method:"post" summary:"客户管理导入接口" auth:"res:SellerProduct:c"`
}

type SellerPtImportExcelRes model.SellerImportOutput
