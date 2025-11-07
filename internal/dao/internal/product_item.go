package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductItemDao is the data access object for table pt_product_item.
type ProductItemDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns ProductItemColumns // columns contains all the column names of Table for convenient usage.
}

// ProductItemColumns defines and stores column names for table pt_product_item.
type ProductItemColumns struct {
	ItemId              string // 商品编号-SKU编号
	ItemName            string // 副标题(DOT):SKU名称
	ItemIndex           string // 索引(DOT)
	ItemImage           string // 产品图片
	ProductId           string // 产品编号
	UnitId              string // 单位ID
	ItemIsDefault       string // 是否为默认展示的商品，必须为item_enable
	ItemNumber          string // SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。
	ItemBarcode         string // 条形码
	ItemCostPrice       string // 成本价
	ItemUnitPrice       string // 商品价格
	ItemMarketPrice     string // 市场价
	ItemUnitPoints      string // 积分价格
	ItemQuantity        string // 商品库存
	ItemQuantityFrozen  string // 商品冻结库存
	ItemMinQuantity     string // 最低安全库存
	ItemMaxQuantity     string // 最高安全库存
	ItemSpec            string // 商品规格序列化(JSON):{spec_id:spec_item_id, spec_id:spec_item_id, spec_id:spec_item_id}
	SpecItemIds         string // 商品规格值编号
	ItemEnable          string // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
	ItemIsChange        string // 被改动(BOOL):0-未改动;1-已改动分销使用
	ItemIsMemDiscount   string // 否参与会员这款(BOOL):true-参与;false-不参与
	ItemWeight          string // 商品重量:KG
	ItemVolume          string // 商品体积:立方米
	ItemFxCommission    string // 微小店分销佣金
	ItemRebate          string // 返利额度
	ItemSrcId           string // 供应商SKU编号
	CategoryId          string // 商品分类
	GroupId             string //
	CourseCategoryId    string // 课程分类
	StoreId             string // 所属店铺
	Version             string // 版本
	CreatedAt           string //
	UpdatedAt           string //
	SaleAt              string // 销售时间
	ItemMinSaleQuantity string // 起售数量
	FreightType         string // 运费类型 (ENUM):100-包邮;200-到付
	VerifyInventoryId   string // 校验库存 10 跟随系统设置; 20 校验库存; 30 不校验库存
	MinorInfo           string // 辅助信息
	ItemShort           string // 简称
}

// productItemColumns holds the columns for table pt_product_item.
var productItemColumns = ProductItemColumns{
	ItemId:              "item_id",
	ItemName:            "item_name",
	ItemIndex:           "item_index",
	ItemImage:           "item_image",
	ProductId:           "product_id",
	UnitId:              "unit_id",
	ItemIsDefault:       "item_is_default",
	ItemNumber:          "item_number",
	ItemBarcode:         "item_barcode",
	ItemCostPrice:       "item_cost_price",
	ItemUnitPrice:       "item_unit_price",
	ItemMarketPrice:     "item_market_price",
	ItemUnitPoints:      "item_unit_points",
	ItemQuantity:        "item_quantity",
	ItemQuantityFrozen:  "item_quantity_frozen",
	ItemMinQuantity:     "item_min_quantity",
	ItemMaxQuantity:     "item_max_quantity",
	ItemSpec:            "item_spec",
	SpecItemIds:         "spec_item_ids",
	ItemEnable:          "item_enable",
	ItemIsChange:        "item_is_change",
	ItemIsMemDiscount:   "item_is_mem_discount",
	ItemWeight:          "item_weight",
	ItemVolume:          "item_volume",
	ItemFxCommission:    "item_fx_commission",
	ItemRebate:          "item_rebate",
	ItemSrcId:           "item_src_id",
	CategoryId:          "category_id",
	GroupId:             "group_id",
	CourseCategoryId:    "course_category_id",
	StoreId:             "store_id",
	Version:             "version",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
	SaleAt:              "sale_at",
	ItemMinSaleQuantity: "item_min_sale_quantity",
	FreightType:         "freight_type",
	VerifyInventoryId:   "verify_inventory_id",
	MinorInfo:           "minor_info",
	ItemShort:           "item_short",
}

// NewProductItemDao creates and returns a new DAO object for table data access.
func NewProductItemDao() *ProductItemDao {
	return &ProductItemDao{
		group:   "pt",
		table:   "pt_product_item",
		columns: productItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductItemDao) Columns() ProductItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
