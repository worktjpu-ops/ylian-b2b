package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductItem is the golang structure of table pt_product_item for DAO operations like Where/Data.
type ProductItem struct {
	g.Meta              `orm:"table:pt_product_item, do:true"`
	ItemId              interface{} // 商品编号-SKU编号
	ItemName            interface{} // 副标题(DOT):SKU名称
	ItemIndex           interface{} // 索引(DOT)
	ItemImage           interface{} // 产品图片
	ProductId           interface{} // 产品编号
	UnitId              interface{} // 单位ID
	ItemIsDefault       interface{} // 是否为默认展示的商品，必须为item_enable
	ItemNumber          interface{} // SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。
	ItemBarcode         interface{} // 条形码
	ItemCostPrice       interface{} // 成本价
	ItemUnitPrice       interface{} // 商品价格
	ItemMarketPrice     interface{} // 市场价
	ItemUnitPoints      interface{} // 积分价格
	ItemQuantity        interface{} // 商品库存
	ItemQuantityFrozen  interface{} // 商品冻结库存
	ItemMinQuantity     interface{} // 最低安全库存
	ItemMaxQuantity     interface{} // 最高安全库存
	ItemSpec            interface{} // 商品规格序列化(JSON):{spec_id:spec_item_id, spec_id:spec_item_id, spec_id:spec_item_id}
	SpecItemIds         interface{} // 商品规格值编号
	ItemEnable          interface{} // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
	ItemIsChange        interface{} // 被改动(BOOL):0-未改动;1-已改动分销使用
	ItemIsMemDiscount   interface{} // 否参与会员这款(BOOL):true-参与;false-不参与
	ItemWeight          interface{} // 商品重量:KG
	ItemVolume          interface{} // 商品体积:立方米
	ItemFxCommission    interface{} // 微小店分销佣金
	ItemRebate          interface{} // 返利额度
	ItemSrcId           interface{} // 供应商SKU编号
	CategoryId          interface{} // 商品分类
	GroupId             interface{} //
	CourseCategoryId    interface{} // 课程分类
	StoreId             interface{} // 所属店铺
	Version             interface{} // 版本
	CreatedAt           *gtime.Time //
	UpdatedAt           *gtime.Time //
	SaleAt              *gtime.Time // 销售时间
	ItemMinSaleQuantity interface{} // 起售数量
	FreightType         interface{} // 运费类型 (ENUM):100-包邮;200-到付
	VerifyInventoryId   interface{} // 校验库存 10 跟随系统设置; 20 校验库存; 30 不校验库存
	MinorInfo           interface{} // 辅助信息
	ItemShort           interface{} // 简称
}
type ProductItemListInput struct {
	ml.BaseList
	Where          ProductItem // 查询条件
	ProductStateId interface{}
}

type ProductItemListOutput struct {
	Items   []*entity.ProductItem // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}
