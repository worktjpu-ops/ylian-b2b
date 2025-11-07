package entity

import "github.com/gogf/gf/v2/os/gtime"

// ProductIndex is the golang structure for table product_index.
type ProductIndex struct {
	ProductId                uint64      `json:"product_id"                  `     // 产品编号:定为SPU编号
	ProductNumber            string      `json:"product_number"              `     // SPU商家编码:货号
	ProductName              string      `json:"product_name"                `     // 产品名称
	ProductNameIndex         string      `json:"product_name_index"          `     // 名称索引关键字(DOT)
	ProductTips              string      `json:"product_tips"            `         // 商品卖点:商品广告词
	ProductImage             string      `json:"product_image"           `         // 商品主图
	ProductVideo             string      `json:"product_video"           `         // 产品视频
	TransportTypeId          uint        `json:"transport_type_id"       `         // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit          uint        `json:"product_buy_limit"       `         // 每人限购
	ProductCommissionRate    float64     `json:"product_commission_rate" `         // 平台佣金比率
	StoreId                  uint        `json:"store_id"                    `     // 店铺编号
	StoreIsOpen              bool        `json:"store_is_open"               `     // 店铺状态(BOOL):0-关闭;1-运营中
	StoreType                uint        `json:"store_type"                  `     // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreCategoryIds         string      `json:"store_category_ids"          `     // 店铺分类(DOT)
	CategoryId               uint        `json:"category_id"                 `     // 商品分类
	CourseCategoryId         uint        `json:"course_category_id"          `     // 课程分类
	GroupId                  int         `json:"group_id"                    `     // 自定义分组ID
	ProductQuantity          float64     `json:"product_quantity"            `     // 商品库存:冗余计算
	ProductWarnQuantity      float64     `json:"product_warn_quantity"       `     // 预警数量
	BrandId                  uint        `json:"brand_id"                    `     // 品牌编号
	ProductServiceTypeIds    string      `json:"product_service_type_ids"    `     // 售后服务(DOT)
	ProductStateId           uint        `json:"product_state_id"            `     // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductSaleDistrictIds   string      `json:"product_sale_district_ids"   `     // 销售区域(DOT): district_id=1000全部区域
	ProductVerifyId          uint        `json:"product_verify_id"           `     // 商品审核(ENUM):3001-审核通过;3002-审核中;3000-审核未通过
	ProductIsInvoices        bool        `json:"product_is_invoices"         `     // 是否开票(BOOL): 1-是; 0-否
	ProductIsReturn          bool        `json:"product_is_return"           `     // 允许退换货(BOOL): 1-是; 0-否
	ProductIsRecommend       bool        `json:"product_is_recommend"        `     // 商品推荐(BOOL):1-是; 0-否
	ProductStockStatus       uint        `json:"product_stock_status"        `     // 缺货状态(ENUM):1-有现货;2-预售商品;3-缺货;4-2至3天
	KindId                   uint        `json:"kind_id"                     `     // 商品种类:1201-实物;1202-虚拟
	ContractTypeIds          string      `json:"contract_type_ids"          `      // 辅助属性值列(DOT):assist_item_id每个都不用 , setFilter(tagid, array(2,3,4));是表示含有标签值2,3,4中的任意一个即符合筛选，这里是or关系。 setFilter(‘tagid’, array(2)); setFilter(‘tagid’, array(3)); 形成and关系| msyql where FIND_IN_SET('1', product_assist_data)
	ProductUnitPriceMin      float64     `json:"product_unit_price_min"      `     // 最低单价
	ProductUnitPriceMax      float64     `json:"product_unit_price_max"      `     // 最高单价
	ProductUnitPointsMin     float64     `json:"product_unit_points_min"     `     // 商品积分
	ProductUnitPointsMax     float64     `json:"product_unit_points_max"     `     // 商品积分
	ProductSaleNum           uint        `json:"product_sale_num"            `     // 销售数量
	ProductFavoriteNum       uint        `json:"product_favorite_num"        `     // 收藏数量
	ProductClick             uint        `json:"product_click"               `     // 点击数量
	ProductEvaluationNum     uint        `json:"product_evaluation_num"      `     // 评价次数
	ProductRegionDistrictIds string      `json:"product_region_district_ids" `     // 所属区域(DOT)
	ProductFreight           float64     `json:"product_freight"             `     // 运费:包邮为0
	ProductTags              string      `json:"product_tags"                `     // 商品标签(DOT)
	StoreIsSelfsupport       bool        `json:"store_is_selfsupport"        `     // 是否自营(BOOL):1-自营;0-非自营
	ProductSpEnable          bool        `json:"product_sp_enable"           `     // 允许分销(BOOL):1-启用分销;0-禁用分销
	ProductDistEnable        bool        `json:"product_dist_enable"         `     // 三级分销允许分销(BOOL):1-启用分销;0-禁用分销
	ProductOrder             uint        `json:"product_order"               `     // 排序:越小越靠前
	ProductSrcId             int64       `json:"product_src_id"              `     // 产品来源编号
	MarketCategoryId         string      `json:"market_category_id"          `     // 所属商圈(DOT)
	StoreLatitude            float64     `json:"store_latitude"              `     // 纬度
	StoreLongitude           float64     `json:"store_longitude"             `     // 经度
	ProductIsVideo           uint        `json:"product_is_video"            `     // 是否视频(BOOL):1-有视频;0-无视频
	ProductTransportId       string      `json:"product_transport_id"        `     // 配送服务(ENUM):1001-快递发货;1002-到店自提;1003-上门服务
	SubsiteId                uint        `json:"subsite_id"                  `     // 所属分站:0-总站
	ProductIsLock            bool        `json:"product_is_lock"             `     // 是否锁定(BOOL):0-未锁定; 1-锁定,参加团购的商品不予许修改
	ProductInventoryLock     uint        `json:"product_inventory_lock"      `     // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	ProductFrom              uint        `json:"product_from"                `     // 商品来源(ENUM):1000-发布;1001-天猫;1002-淘宝;1003-阿里巴巴;1004-京东;
	Version                  uint        `json:"version"                     `     // 乐观锁
	CreatedAt                *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt                *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 跟新时间
	SaleAt                   *gtime.Time `json:"sale_at"      orm:"sale_at"      ` //
}
