package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductBrand is the golang structure of table pt_product_brand for DAO operations like Where/Data.
type ProductBrand struct {
	g.Meta         `orm:"table:pt_product_brand, do:true"`
	BrandId        interface{} // 品牌编号
	BrandName      interface{} // 品牌名称
	BrandCode      interface{} // 品牌拼音
	BrandInitial   interface{} // 首字母
	BrandDesc      interface{} // 品牌描述
	CategoryId     interface{} // 所属分类:一级分类即可
	BrandShowType  interface{} // 展示方式(ENUM):1-图片; 2-文字  | 在“全部品牌”页面的展示方式，如果设置为“图片”则显示该品牌的“品牌图片标识”，如果设置为“文字”则显示该品牌的“品牌名”
	BrandImage     interface{} // 品牌LOGO
	BrandRecommend interface{} // 是否推荐(BOOL):1-是; 0-否
	BrandEnable    interface{} // 是否启用(BOOL):1-启用; 0-禁用
	StoreId        interface{} // 店铺编号
	BrandApply     interface{} // 品牌申请(ENUM):0-申请中; 1-通过 | 申请功能是会员使用，系统后台默认为1
	BrandBg        interface{} // 背景图
	BrandSort      interface{} // 排序
}

type ProductBrandListInput struct {
	ml.BaseList
	Where ProductBrand // 查询条件
}

type ProductBrandListOutput struct {
	Items   []*entity.ProductBrand // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type ProductBrandListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
