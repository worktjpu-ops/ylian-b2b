package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductImage is the golang structure of table pt_product_image for DAO operations like Where/Data.
type ProductImage struct {
	g.Meta           `orm:"table:pt_product_image, do:true"`
	ProductImageId   interface{} // 商品图片编号
	ProductId        interface{} // 产品编号:product_id-color_id
	StoreId          interface{} // 店铺编号
	ColorId          interface{} // 系统默认颜色规格Id/spec_item_id, 如果没有则一条记录为0
	ColorName        interface{} // 规格值
	ItemImageDefault interface{} // 商品主图
	ItemImageOther   interface{} // 副图(DOT)
	ItemVideo        interface{} // 视频地址
}

type ProductImageListInput struct {
	ml.BaseList
	Where ProductImage // 查询条件
}

type ProductImageListOutput struct {
	Items   []*entity.ProductImage // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type ProductImageListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
