package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductBase is the golang structure of table pt_product_base for DAO operations like Where/Data.
type ProductBase struct {
	g.Meta                `orm:"table:pt_product_base, do:true"`
	ProductId             interface{} // 产品编号
	ProductNumber         interface{} // SPU货号:货号
	ProductName           interface{} // 产品名称
	ProductTips           interface{} // 商品卖点:商品广告词
	StoreId               interface{} // 店铺编号
	ProductImage          interface{} // 商品主图
	ProductVideo          interface{} // 产品视频
	TransportTypeId       interface{} // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit       interface{} // 每人限购
	ProductCommissionRate interface{} // 平台佣金比率
}

type ProductBaseListInput struct {
	ml.BaseList
	Where ProductBase // 查询条件
}

type ProductBaseListOutput struct {
	Items   []*entity.ProductBase // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type ProductBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
