package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductIndexDao is the data access object for table pt_product_index.
type ProductIndexDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ProductIndexColumns // columns contains all the column names of Table for convenient usage.
}

// ProductIndexColumns defines and stores column names for table pt_product_index.
type ProductIndexColumns struct {
	ProductId                string // 产品编号:定为SPU编号
	ProductNumber            string // SPU商家编码:货号
	ProductName              string // 产品名称
	ProductNameIndex         string // 名称索引关键字(DOT)
	ProductTips              string // 商品卖点:商品广告词
	ProductImage             string // 商品主图
	ProductVideo             string // 产品视频
	TransportTypeId          string // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit          string // 每人限购
	ProductCommissionRate    string // 平台佣金比率
	StoreId                  string // 店铺编号
	StoreIsOpen              string // 店铺状态(BOOL):0-关闭;1-运营中
	StoreType                string // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreCategoryIds         string // 店铺分类(DOT)
	CategoryId               string // 商品分类
	CourseCategoryId         string // 课程分类
	GroupId                  string // 自定义分组ID
	ProductQuantity          string // 商品库存:冗余计算
	ProductWarnQuantity      string // 预警数量
	BrandId                  string // 品牌编号
	ProductServiceTypeIds    string // 售后服务(DOT)
	ProductStateId           string // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductSaleDistrictIds   string // 销售区域(DOT): district_id=1000全部区域
	ProductVerifyId          string // 商品审核(ENUM):3001-审核通过;3002-审核中;3000-审核未通过
	ProductIsInvoices        string // 是否开票(BOOL): 1-是; 0-否
	ProductIsReturn          string // 允许退换货(BOOL): 1-是; 0-否
	ProductIsRecommend       string // 商品推荐(BOOL):1-是; 0-否
	ProductStockStatus       string // 缺货状态(ENUM):1-有现货;2-预售商品;3-缺货;4-2至3天
	KindId                   string // 商品种类:1201-实物;1202-虚拟
	ContractTypeIds          string // 消费者保障(DOT):由店铺映射到商品
	ProductUnitPriceMin      string // 最低单价
	ProductUnitPriceMax      string // 最高单价
	ProductUnitPointsMin     string // 商品积分
	ProductUnitPointsMax     string // 商品积分
	ProductSaleNum           string // 销售数量
	ProductFavoriteNum       string // 收藏数量
	ProductClick             string // 点击数量
	ProductEvaluationNum     string // 评价次数
	ProductRegionDistrictIds string // 所属区域(DOT)
	ProductFreight           string // 运费:包邮为0
	ProductTags              string // 商品标签(DOT)
	StoreIsSelfsupport       string // 是否自营(BOOL):1-自营;0-非自营
	ProductSpEnable          string // 允许分销(BOOL):1-启用分销;0-禁用分销
	ProductDistEnable        string // 三级分销允许分销(BOOL):1-启用分销;0-禁用分销
	ProductOrder             string // 排序:越小越靠前
	ProductSrcId             string // 产品来源编号
	MarketCategoryId         string // 所属商圈(DOT)
	StoreLatitude            string // 纬度
	StoreLongitude           string // 经度
	ProductIsVideo           string // 是否视频(BOOL):1-有视频;0-无视频
	ProductTransportId       string // 配送服务(ENUM):1001-快递发货;1002-到店自提;1003-上门服务
	SubsiteId                string // 所属分站:0-总站
	ProductIsLock            string // 是否锁定(BOOL):0-未锁定; 1-锁定,参加团购的商品不予许修改
	ProductInventoryLock     string // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	ProductFrom              string // 商品来源(ENUM):1000-发布;1001-天猫;1002-淘宝;1003-阿里巴巴;1004-京东;
	Version                  string // 乐观锁
	CreatedAt                string //
	UpdatedAt                string //
	SaleAt                   string //
}

// productIndexColumns holds the columns for table pt_product_index.
var productIndexColumns = ProductIndexColumns{
	ProductId:                "product_id",
	ProductNumber:            "product_number",
	ProductName:              "product_name",
	ProductNameIndex:         "product_name_index",
	ProductTips:              "product_tips",
	ProductImage:             "product_image",
	ProductVideo:             "product_video",
	TransportTypeId:          "transport_type_id",
	ProductBuyLimit:          "product_buy_limit",
	ProductCommissionRate:    "product_commission_rate",
	StoreId:                  "store_id",
	StoreIsOpen:              "store_is_open",
	StoreType:                "store_type",
	StoreCategoryIds:         "store_category_ids",
	CategoryId:               "category_id",
	CourseCategoryId:         "course_category_id",
	GroupId:                  "group_id",
	ProductQuantity:          "product_quantity",
	ProductWarnQuantity:      "product_warn_quantity",
	BrandId:                  "brand_id",
	ProductServiceTypeIds:    "product_service_type_ids",
	ProductStateId:           "product_state_id",
	ProductSaleDistrictIds:   "product_sale_district_ids",
	ProductVerifyId:          "product_verify_id",
	ProductIsInvoices:        "product_is_invoices",
	ProductIsReturn:          "product_is_return",
	ProductIsRecommend:       "product_is_recommend",
	ProductStockStatus:       "product_stock_status",
	KindId:                   "kind_id",
	ContractTypeIds:          "contract_type_ids",
	ProductUnitPriceMin:      "product_unit_price_min",
	ProductUnitPriceMax:      "product_unit_price_max",
	ProductUnitPointsMin:     "product_unit_points_min",
	ProductUnitPointsMax:     "product_unit_points_max",
	ProductSaleNum:           "product_sale_num",
	ProductFavoriteNum:       "product_favorite_num",
	ProductClick:             "product_click",
	ProductEvaluationNum:     "product_evaluation_num",
	ProductRegionDistrictIds: "product_region_district_ids",
	ProductFreight:           "product_freight",
	ProductTags:              "product_tags",
	StoreIsSelfsupport:       "store_is_selfsupport",
	ProductSpEnable:          "product_sp_enable",
	ProductDistEnable:        "product_dist_enable",
	ProductOrder:             "product_order",
	ProductSrcId:             "product_src_id",
	MarketCategoryId:         "market_category_id",
	StoreLatitude:            "store_latitude",
	StoreLongitude:           "store_longitude",
	ProductIsVideo:           "product_is_video",
	ProductTransportId:       "product_transport_id",
	SubsiteId:                "subsite_id",
	ProductIsLock:            "product_is_lock",
	ProductInventoryLock:     "product_inventory_lock",
	ProductFrom:              "product_from",
	Version:                  "version",
	CreatedAt:                "created_at",
	UpdatedAt:                "updated_at",
	SaleAt:                   "sale_at",
}

// NewProductIndexDao creates and returns a new DAO object for table data access.
func NewProductIndexDao() *ProductIndexDao {
	return &ProductIndexDao{
		group:   "pt",
		table:   "pt_product_index",
		columns: productIndexColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductIndexDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductIndexDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductIndexDao) Columns() ProductIndexColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductIndexDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductIndexDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductIndexDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
