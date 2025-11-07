package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductIndex is the golang structure of table pt_product_index for DAO operations like Where/Data.
type ProductIndex struct {
	g.Meta                   `orm:"table:pt_product_index, do:true"`
	ProductId                interface{} // 产品编号:定为SPU编号
	ProductNumber            interface{} // SPU商家编码:货号
	ProductName              interface{} // 产品名称
	ProductNameIndex         interface{} // 名称索引关键字(DOT)
	ProductTips              interface{} // 商品卖点:商品广告词
	ProductImage             interface{} // 商品主图
	ProductVideo             interface{} // 产品视频
	TransportTypeId          interface{} // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit          interface{} // 每人限购
	ProductCommissionRate    interface{} // 平台佣金比率
	StoreId                  interface{} // 店铺编号
	StoreIsOpen              interface{} // 店铺状态(BOOL):0-关闭;1-运营中
	StoreType                interface{} // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreCategoryIds         interface{} // 店铺分类(DOT)
	CategoryId               interface{} // 商品分类
	CourseCategoryId         interface{} // 课程分类
	GroupId                  interface{} // 自定义分组ID
	ProductQuantity          interface{} // 商品库存:冗余计算
	ProductWarnQuantity      interface{} // 预警数量
	BrandId                  interface{} // 品牌编号
	ProductServiceTypeIds    interface{} // 售后服务(DOT)
	ProductStateId           interface{} // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductSaleDistrictIds   interface{} // 销售区域(DOT): district_id=1000全部区域
	ProductVerifyId          interface{} // 商品审核(ENUM):3001-审核通过;3002-审核中;3000-审核未通过
	ProductIsInvoices        interface{} // 是否开票(BOOL): 1-是; 0-否
	ProductIsReturn          interface{} // 允许退换货(BOOL): 1-是; 0-否
	ProductIsRecommend       interface{} // 商品推荐(BOOL):1-是; 0-否
	ProductStockStatus       interface{} // 缺货状态(ENUM):1-有现货;2-预售商品;3-缺货;4-2至3天
	KindId                   interface{} // 商品种类:1201-实物;1202-虚拟
	ContractTypeIds          interface{} // 消费者保障(DOT):由店铺映射到商品
	ProductUnitPriceMin      interface{} // 最低单价
	ProductUnitPriceMax      interface{} // 最高单价
	ProductUnitPointsMin     interface{} // 商品积分
	ProductUnitPointsMax     interface{} // 商品积分
	ProductSaleNum           interface{} // 销售数量
	ProductFavoriteNum       interface{} // 收藏数量
	ProductClick             interface{} // 点击数量
	ProductEvaluationNum     interface{} // 评价次数
	ProductRegionDistrictIds interface{} // 所属区域(DOT)
	ProductFreight           interface{} // 运费:包邮为0
	ProductTags              interface{} // 商品标签(DOT)
	StoreIsSelfsupport       interface{} // 是否自营(BOOL):1-自营;0-非自营
	ProductSpEnable          interface{} // 允许分销(BOOL):1-启用分销;0-禁用分销
	ProductDistEnable        interface{} // 三级分销允许分销(BOOL):1-启用分销;0-禁用分销
	ProductOrder             interface{} // 排序:越小越靠前
	ProductSrcId             interface{} // 产品来源编号
	MarketCategoryId         interface{} // 所属商圈(DOT)
	StoreLatitude            interface{} // 纬度
	StoreLongitude           interface{} // 经度
	ProductIsVideo           interface{} // 是否视频(BOOL):1-有视频;0-无视频
	ProductTransportId       interface{} // 配送服务(ENUM):1001-快递发货;1002-到店自提;1003-上门服务
	SubsiteId                interface{} // 所属分站:0-总站
	ProductIsLock            interface{} // 是否锁定(BOOL):0-未锁定; 1-锁定,参加团购的商品不予许修改
	ProductInventoryLock     interface{} // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	ProductFrom              interface{} // 商品来源(ENUM):1000-发布;1001-天猫;1002-淘宝;1003-阿里巴巴;1004-京东;
	Version                  interface{} // 乐观锁
	CreatedAt                *gtime.Time //
	UpdatedAt                *gtime.Time //
	SaleAt                   *gtime.Time //
}

type ProductIndexListInput struct {
	ml.BaseList
	Where ProductIndex // 查询条件
}

type ProductIndexListOutput struct {
	Items   []*entity.ProductIndex // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type ProductIndexListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
