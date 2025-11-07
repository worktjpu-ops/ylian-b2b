package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品添加
// ---------------------------------------------------------------------------------------------------------------------

type SaveScope struct {
	ScopeObj ScopeObjEnum `json:"scope_obj"   v:"in:tag,store"` // 可见范围对象：tag 标签；store 店铺
	ScopeVal int64        `json:"scope_val" `                   // 可见范围对象值
}

type SaveSpec struct {
	SpecName     string `json:"spec_name"      v:"y_spec_key"`
	SpecItemName string `json:"spec_item_name" v:"y_spec_val"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品添加
// ---------------------------------------------------------------------------------------------------------------------

type AddProductInput struct {
	ProductId            uint64       `json:"product_id"             `                                    // 产品编号:定为SPU编号
	ProductName          string       `json:"product_name"           v:"required|y_product_name#请输入商品名称"` // 产品名称
	ProductNameIndex     string       `json:"product_name_index"     `                                    // 名称索引关键字(DOT),搜索关键字
	ProductImage         string       `json:"product_image"          v:"url"`                             // 商品主图
	ProductOrder         uint         `json:"product_order"          `                                    // 排序:越小越靠前
	GroupId              []uint       `json:"group_id"               `                                    // 商品店铺分组
	ProductTags          []int64      `json:"product_tags"           `                                    // 商品标签(DOT)
	ProductDetail        string       `json:"product_detail"         `                                    // 商品描述
	ScopeOpt             ScopeOptEnum `json:"scope_opt"              v:"in:ALL,IN,NOT"`                   // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	Scope                []SaveScope  `json:"scope"`
	ProductInventoryLock uint         `json:"product_inventory_lock" v:"in:1001,1002#请输入库存扣减方法" d:"1001"` // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;

	Skus        []*AddSku         `json:"skus"                 v:"required#请输入商品"`   // 商品
	Prices      []*AddSkuPrice    `json:"prices"               v:"required#请输入商品价格"` // 商品价格
	Units       []*AddSkuUnit     `json:"units"                v:"required#请输入商品单位"` // 商品单位
	DefaultUnit AddSkuDefaultUnit `json:"default_unit"         v:"required#请输入默认单位"` // 默认单位
	MinorInfo   SkuMinorInfo      `json:"minor_info"           `                     // 辅助信息
}
type AddProductParams struct {
	AddProductInput
	IsExport bool
}
type AddSku struct {
	ItemId uint64 `json:"item_id"      `

	ItemShort       string      `json:"item_short"      v:"y_sku_short"`   // 商品简称
	ItemNumber      string      `json:"item_number"     v:"y_sku_number"`  // SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。
	ItemBarcode     string      `json:"item_barcode"    v:"y_sku_barcode"` // 条形码
	ItemMinQuantity float64     `json:"item_min_quantity"   `              // 最低安全库存
	ItemMaxQuantity float64     `json:"item_max_quantity"   `              // 最高安全库存
	Specs           []*SaveSpec `json:"specs"   `

	// 用于导入，当 IsExport == true 时
	Prices []*AddSkuPrice `json:"-"` // 商品价格
	Units  []*AddSkuUnit  `json:"-"` // 商品单位
}

type AddSkuUnit struct {
	UnitName   string `json:"unit_name"      v:"required|y_unit_name#请输入单位名称"`
	UnitRate   int    `json:"unit_rate"      v:"required|min:1|max:99999999#请输入单位关系|单位关系不能小于1|单位关系不能大于99999999"`
	IsBase     bool   `json:"is_base"        d:"false"`
	IsSale     bool   `json:"is_sale"        d:"true"` // 分销单位
	IsPurchase bool   `json:"is_purchase"    d:"true"` // 采购单位
}
type AddSkuPrice struct {
	UnitName      string  `json:"unit_name"      v:"required|y_unit_name#请输入单位名称"`
	ItemCostPrice float64 `json:"item_cost_price"     ` // 成本价
	ItemUnitPrice float64 `json:"item_unit_price"     ` // 市场价
	MaxSalePrice  float64 `json:"max_sale_price"      ` // 最高售价
	MinSalePrice  float64 `json:"min_sale_price"      ` // 最低售价
}
type AddSkuDefaultUnit struct {
	StockUnitName    string `json:"stock_unit_name"    v:"required|y_unit_name#请输入单位名称"` // 库存单位
	SaleUnitName     string `json:"sale_unit_name"     v:"required|y_unit_name#请输入单位名称"` // 销售单位
	PurchaseUnitName string `json:"purchase_unit_name" v:"required|y_unit_name#请输入单位名称"` // 采购单位
}
type SkuMinorInfo struct {
	// 商品状态
	ProductStateId ProductStateEnum `json:"product_state_id" d:"1001"` // 商品状态
	// 商品品牌
	BrandId uint `json:"brand_id"` // 商品品牌
	// 校验库存
	VerifyInventoryId VerifyInventoryEnum `json:"verify_inventory_id"` // 校验库存
	// 商品重量
	ProductWeight float64 `json:"product_weight"` // 商品重量
	// 产地
	ProductOrigin string `json:"product_origin"` // 产地
	// 保质期
	SellByDate     uint   `json:"sell_by_date"` // 保质期
	SellByDateUnit string `json:"sell_by_date_unit"`
	// 起订量
	MiniSaleQuantity uint `json:"mini_sale_quantity"` // 起订量

	FreightUnitName string          `json:"freight_unit_name"` // 运费单位
	FreightType     FreightTypeEnum `json:"freight_type"     ` // 运费类型

	ItemIsMemDiscount bool `json:"item_is_mem_discount"   d:"true"`

	// 商品图片
	Images []string `json:"images"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品SKU添加
// ---------------------------------------------------------------------------------------------------------------------

type SpuSpecAddInput struct {
	ProductId uint64 `json:"product_id"        ` // 产品编号:定为SPU编号

	Spec []*SpuSpecEditInput `json:"spec"   `
	Skus []*AddSku           `json:"skus"     ` // 商品
}

// ---------------------------------------------------------------------------------------------------------------------
// 修改商品规格/单位
// ---------------------------------------------------------------------------------------------------------------------

type SpecEditVo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}
type SpuSpecEditInput struct {
	ProductId uint64       `json:"product_id"        v:"required#请输入商品编号"`  // 产品编号
	Spec      SpecEditVo   `json:"spec"              v:"required#请输入新规格名称"` // 规格名称
	SpecItems []SpecEditVo `json:"spec_items"        v:"required#请输入规格值名称"`
}
type SpuUnit struct {
	UnitId   int64  `json:"unit_id"    v:"required#请输入单位编号"`
	UnitName string `json:"unit_name"   v:"required#请输入单位名称"`
}

type SpuUnitEditInput struct {
	ProductId uint64    `json:"product_id"        v:"required#请输入商品编号"` // 产品编号
	Unit      []SpuUnit `json:"unit"              v:"required#请输入单位名称"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerProductIndexVo struct {
	ProductId        uint64 `json:"product_id"                  ` // 产品编号:定为SPU编号
	ProductName      string `json:"product_name"                ` // 产品名称
	ProductNameIndex string `json:"product_name_index"          ` // 名称索引关键字(DOT)
	ProductImage     string `json:"product_image"               ` // 商品主图
	ProductOrder     uint   `json:"product_order"               ` // 排序:越小越靠前
	StoreId          uint   `json:"store_id"                    ` // 店铺编号
	CategoryId       uint   `json:"category_id"                 ` // 商品分类
	//GroupId          int    `json:"group_id"                    ` // 自定义分组ID

	TransportTypeId      uint        `json:"transport_type_id"       `     // 选择售卖区域:完成售卖区域及运费设置
	ProductQuantity      float64     `json:"product_quantity"            ` // 商品库存:冗余计算
	ProductStateId       uint        `json:"product_state_id"            ` // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductUnitPriceMin  float64     `json:"product_unit_price_min"      ` // 最低单价
	ProductUnitPriceMax  float64     `json:"product_unit_price_max"      ` // 最高单价
	ProductSaleNum       float64     `json:"product_sale_num"            ` // 销售数量
	ProductFavoriteNum   uint        `json:"product_favorite_num"        ` // 收藏数量
	ProductClick         uint        `json:"product_click"               ` // 点击数量
	ProductEvaluationNum uint        `json:"product_evaluation_num"      ` // 评价次数
	ProductInventoryLock uint        `json:"product_inventory_lock"      ` // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	CreatedAt            *gtime.Time `json:"created_at"`                   // 创建时间
	UpdatedAt            *gtime.Time `json:"updated_at"`                   // 跟新时间
	SaleAt               *gtime.Time `json:"sale_at"`                      // 跟新时间

	CategoryName string `json:"category_name"            ` // 分类名称
}
type SellerSkuDetailVo struct {
	entity.ProductItem
	SkuSpec     []*ISpecVo             `json:"sku_spec" `
	ItemUnit    []*ProductItemUnitVo   `json:"item_unit" `
	Groups      []*entity.ProductGroup `json:"groups"`
	MinorInfoVo *SkuMinorInfo          `json:"minor_info_vo"`
}
type SellerSkuDetailOutput struct {
	ProductIndex *SellerProductIndexVo `json:"product_index" `
	Sku          *SellerSkuDetailVo    `json:"sku" `

	ReleaseScope []*ProductReleaseScopeVo `json:"release_scope"`
	ScopeOpt     ScopeOptEnum             `json:"scope_opt"` // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	Groups       []*entity.ProductGroup   `json:"groups"`
}

type SellerSpuDetailOutput struct {
	ProductIndex *SellerProductIndexVo `json:"product_index" `
	Skus         []*SellerSkuDetailVo  `json:"skus" `

	ProductDetail string                   `json:"product_detail"           ` // 商品描述
	ReleaseScope  []*ProductReleaseScopeVo `json:"release_scope"`
	ScopeOpt      ScopeOptEnum             `json:"scope_opt"` // 可见范围运算：IN 当前分组可见；NOT 当前分组不可见
	SkuSpec       []*ISpecVo               `json:"sku_spec" `
	SpuTags       []*entity.ProductTag     `json:"spu_tags"`
	Groups        []*entity.ProductGroup   `json:"groups"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品SKU列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerSkuListInput struct {
	ml.BaseList
	TimeRange
	Search         string             `json:"search"                  ` // 搜索
	CategoryId     []uint             `json:"category_id"  `            // 商品分类
	ItemId         []uint64           `json:"item_id"  `
	ProductId      []uint64           `json:"product_id"  `
	Tag            string             `json:"tag"`                          // 商品标签
	ProductStateId []ProductStateEnum `json:"product_state_id"            ` // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	StoreId        uint               `json:"store_id"             `        // 所属店铺

	IsShowSaleNum bool `json:"is_show_sale_num"`
	// 用于创建订单时，展示库存和客户价格
	WarehouseId     uint64 `json:"warehouse_id"`      // 仓库ID
	IsShowWarehouse bool   `json:"is_show_warehouse"` // 是否展示仓库库存，true 必须指定仓库ID
	BuyerStoreId    uint   `json:"buyer_store_id"`    // 客户ID
	IsShowDiscount  bool   `json:"is_show_discount"`  // 是否展示折扣价，true 必须指定客户ID
}

type SellerSkuListVo struct {
	SellerSkuDetailVo
	CategoryName string  `json:"category_name"            ` // 分类名称
	SaleNum      float64 `json:"sale_num"`                  // 销售数量
	// 用于创建订单时，展示库存和客户价格
	Extra *SellerSkuListExtra `json:"extra"`
}

type SellerSkuListExtra struct {
	// 用于创建订单时，展示库存和客户价格
	IsShowWarehouse bool                  `json:"is_show_warehouse"` // 是否展示仓库库存，true 必须指定仓库ID
	WarehouseId     uint64                `json:"warehouse_id"`      // 仓库ID
	WarehouseItem   *entity.WarehouseItem `json:"warehouse_item"`
	WarehouseBase   *entity.WarehouseBase `json:"warehouse_base"`

	IsShowDiscount bool              `json:"is_show_discount"` // 是否展示折扣价，true 必须指定客户ID
	BuyerStoreId   uint              `json:"buyer_store_id"`   // 客户ID
	DiscountMap    map[int64]float64 `json:"discount_map"`     // 折扣价，根据单位ID map[unitId]price(协议价、会员价)
}
type SellerSkuListOutput ml.Pagination[*SellerSkuListVo]

// ---------------------------------------------------------------------------------------------------------------------
// 商品SPU列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerSpuListInput struct {
	ml.BaseList
	TimeRange
	Search         string             `json:"search"                  ` // 搜索
	CategoryId     []uint             `json:"category_id"  `            // 商品分类
	GroupId        []uint             `json:"group_id"  `               // 商品分组
	WarehouseId    []uint             `json:"warehouse_id"  `           // 所属仓库
	ProductTagId   []uint             `json:"product_tag_id"`           // 商品标签
	ProductId      []uint64           `json:"product_id"  `
	Tag            string             `json:"tag"`                   // 商品标签
	ProductStateId []ProductStateEnum `json:"product_state_id"`      // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	StoreId        uint               `json:"store_id"             ` // 所属店铺
	IsContainSku   bool               `json:"is_contain_sku"`
	OtherFlag      []string           `json:"other_flag"`
}
type SellerSpuListVo struct {
	SellerProductIndexVo
	IsStockAlert bool                    `json:"is_stock_alert"` // 是否库存预警
	Skus         []*SellerSkuListVo      `json:"skus"`
	Groups       []*entity.ProductGroup  `json:"groups"`
	Tags         []*entity.ProductTag    `json:"tags"`
	Warehouses   []*entity.WarehouseBase `json:"warehouses"`
}
type SellerSpuListOutput ml.Pagination[*SellerSpuListVo]

// ---------------------------------------------------------------------------------------------------------------------
// 商品发布范围
// ---------------------------------------------------------------------------------------------------------------------

type ProductReleaseScopeVo struct {
	entity.ProductReleaseScope
	ScopeTag   *entity.StoreTag `json:"scope_tag"`
	ScopeStore *StoreBaseVo     `json:"scope_store"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 导入商品
// ---------------------------------------------------------------------------------------------------------------------

type SellerImportOutput struct {
	ErrFilePath string      `json:"err_file_path"`
	Msg         interface{} `json:"msg"`
}
