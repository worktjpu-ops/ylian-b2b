package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 采购清单：添加
// ---------------------------------------------------------------------------------------------------------------------

type StoreCartSaveInput struct {
	CartItems []*do.StoreCartItem `json:"cart_items"` // 采购清单详情
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购清单列表
// ---------------------------------------------------------------------------------------------------------------------

type StoreCartListInput struct {
	ml.BaseList
	Where do.StoreCartItem // 查询条件
}

// StoreCartItemVo 店铺采购清单视图对象
type StoreCartItemVo struct {
	entity.StoreCartItem
	ItemName            string     `json:"item_name"            `  // 副标题(DOT):SKU名称
	CategoryId          uint       `json:"category_id"          `  // 商品分类
	CategoryName        string     `json:"category_name"        `  // 商品分类
	AvailableQuantity   float64    `json:"available_quantity"`     // 可用库存
	ItemMinSaleQuantity int64      `json:"item_min_sale_quantity"` // 起售数量
	ItemSalePrice       float64    `json:"sale_price"`             // 商品销售价
	ItemEnable          uint       `json:"item_enable"          `  // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
	SkuSpec             []*ISpecVo `json:"sku_spec"            `   // 商品规格

	ProductStoreId uint         `json:"product_store_id"` // 店铺编号
	ProductStore   *StoreBaseVo `json:"product_store"`    // 店铺信息
}

// StoreCartOutput 店铺采购清单输出
type StoreCartOutput struct {
	CartItems []*StoreCartItemVo `json:"cart_items"` // 采购清单详情
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购清单：预测
// ---------------------------------------------------------------------------------------------------------------------

// StoreCartPredictionInput 店铺采购预测清单视图对象
type StoreCartPredictionInput struct {
	StoreId   uint        `json:"store_id"                  ` // 店铺编号
	StartTime *gtime.Time `json:"start_time"`
	EndTime   *gtime.Time `json:"end_time"`
	Tag       string      `json:"tag" `
}

// StoreCartPredictionItemVo 店铺采购预测清单视图对象
type StoreCartPredictionItemVo struct {
	StoreBaseVo
	ProductId int64  `json:"product_id"`            // 产品编号
	ItemId    int64  `json:"item_id"`               // 商品编号
	UnitId    int64  `json:"unit_id"`               // 单位编码
	ItemName  string `json:"item_name"            ` // 副标题(DOT):SKU名称

	PredictionNum float64 `json:"prediction_num"` // 预测数量
}

// StoreCartPredictionOutput 店铺采购预测清单输出
type StoreCartPredictionOutput struct {
	CartItems             []*StoreCartPredictionItemVo `json:"cart_items"`                         // 采购清单详情
	LastOrderUserId       uint                         `json:"last_order_user_id"                ` // 用户编号
	LastOrderUserNickname string                       `json:"last_order_user_nickname"          ` // 用户昵称
	LastOrderCreatedAt    *gtime.Time                  `json:"last_order_create_at"          `     // 用户昵称
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购清单：统计
// ---------------------------------------------------------------------------------------------------------------------

type StoreCartStatOutput struct {
	SkuNum int `json:"sku_num"          ` // SKU数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购清单模板列表
// ---------------------------------------------------------------------------------------------------------------------

type StoreCartTplListInput struct {
	ml.BaseList
	Where do.StoreCartTpl // 查询条件
}

type StoreCartTplListOutput struct {
	Items   []*entity.StoreCartTpl // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购清单模板详情列表
// ---------------------------------------------------------------------------------------------------------------------

type StoreCartTplItemListInput struct {
	ml.BaseList
	Where do.StoreCartTplItem // 查询条件
}

type StoreCartTplItemListOutput struct {
	Items   []*StoreCartTplItemVo // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}
type StoreCartTplItemVo struct {
	entity.StoreCartTplItem
	ItemName          string  `json:"item_name"            ` // 副标题(DOT):SKU名称
	CategoryId        uint    `json:"category_id"          ` // 商品分类
	CategoryName      string  `json:"category_name"        ` // 商品分类
	AvailableQuantity float64 `json:"available_quantity"`    // 可用库存
	ItemSalePrice     float64 `json:"sale_price"`            // 商品销售价
}
