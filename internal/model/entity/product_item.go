package entity

import "github.com/gogf/gf/v2/os/gtime"

// ProductItem is the golang structure for table product_item.
type ProductItem struct {
	ItemId              uint64      `json:"item_id"              `                                // 商品编号-SKU编号
	ItemName            string      `json:"item_name"            `                                // 副标题(DOT):SKU名称
	ItemImage           string      `json:"item_image"           `                                // 商品主图
	ItemIndex           string      `json:"item_index"           `                                // 索引(DOT)
	ProductId           uint64      `json:"product_id"           `                                // 产品编号
	UnitId              int64       `json:"unit_id"             `                                 // 单位ID
	ItemIsDefault       bool        `json:"item_is_default"      `                                // 是否为默认展示的商品，必须为item_enable
	ItemNumber          string      `json:"item_number"          `                                // SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。
	ItemBarcode         string      `json:"item_barcode"         `                                // 条形码
	ItemCostPrice       float64     `json:"item_cost_price"      `                                // 成本价
	ItemUnitPrice       float64     `json:"item_unit_price"      `                                // 零售价
	ItemMarketPrice     float64     `json:"item_market_price"    `                                // 市场价
	ItemUnitPoints      float64     `json:"item_unit_points"     `                                // 积分价格
	ItemMinSaleQuantity int64       `json:"item_min_sale_quantity" orm:"item_min_sale_quantity" ` // 起售数量
	ItemQuantity        float64     `json:"item_quantity"        `                                // 商品库存
	ItemQuantityFrozen  float64     `json:"item_quantity_frozen" `                                // 商品冻结库存
	ItemMinQuantity     float64     `json:"item_min_quantity"   `                                 // 最低安全库存
	ItemMaxQuantity     float64     `json:"item_max_quantity"   `                                 // 最高安全库存
	ItemSpec            string      `json:"-"            `                                        // @废弃 商品规格序列化(JSON):{spec_id:spec_item_id, spec_id:spec_item_id, spec_id:spec_item_id}
	SpecItemIds         string      `json:"-"        `                                            // @废弃 商品规格值编号
	ItemEnable          uint        `json:"item_enable"          `                                // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
	ItemIsChange        bool        `json:"item_is_change"       `                                // 被改动(BOOL):0-未改动;1-已改动分销使用
	ItemIsMemDiscount   bool        `json:"item_is_mem_discount"       `                          // 是否参与会员这款(BOOL):true-参与;false-不参与
	ItemWeight          float64     `json:"item_weight"          `                                // 商品重量:KG
	ItemVolume          float64     `json:"item_volume"          `                                // 商品体积:立方米
	ItemFxCommission    float64     `json:"item_fx_commission"   `                                // 微小店分销佣金
	ItemRebate          float64     `json:"item_rebate"          `                                // 返利额度
	ItemSrcId           int64       `json:"item_src_id"          `                                // 供应商SKU编号
	CategoryId          uint        `json:"category_id"          `                                // 商品分类
	GroupId             uint        `json:"group_id"          `                                   // 商品分类
	CourseCategoryId    uint        `json:"-"   `                                                 // 课程分类
	StoreId             uint        `json:"store_id"             `                                // 所属店铺
	Version             uint        `json:"-"              `                                      // 版本
	CreatedAt           *gtime.Time `json:"created_at"             orm:"created_at"             ` //
	UpdatedAt           *gtime.Time `json:"updated_at"             orm:"updated_at"             ` //
	SaleAt              *gtime.Time `json:"sale_at"                orm:"sale_at"                ` // 销售时间
	FreightType         int         `json:"freight_type"           orm:"freight_type"           ` // 运费类型 (ENUM):100-包邮;200-到付
	VerifyInventoryId   int         `json:"verify_inventory_id"    orm:"verify_inventory_id"    ` // 校验库存 10 跟随系统设置; 20 校验库存; 30 不校验库存
	MinorInfo           string      `json:"minor_info"             orm:"minor_info"             ` // 辅助信息
	ItemShort           string      `json:"item_short"             orm:"item_short"             ` // 简称

	// 表中不存在的字段
	AvailableQuantity float64 `json:"available_quantity" gorm:"-"`   // 可用库存
	ItemSalePrice     float64 `json:"item_sale_price" gorm:"-"`      // 商品销售价, 零售价 - 活动价
	ActivityId        int64   `json:"activity_id" gorm:"-"`          // 当前使用活动编号, @废弃
	SalePriceFromType uint    `json:"sale_price_from_type" gorm:"-"` // 10:商品销售价（零售价 - 活动价);  20: 协议价;  30：零售价; 40：成本价; 50：市场价; 60：客群价
}
