package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/utility/core/ml"
)

// ProductItemEditStateReq 商品SKU状态编辑接口
type ProductItemEditStateReq struct {
	g.Meta `path:"/manage/pt/productItem/editState" tags:"商品SKU" method:"post" summary:"商品SKU状态编辑接口"`

	ItemId     uint64 `json:"item_id"              ` // 商品编号-SKU编号
	ItemEnable uint   `json:"item_enable"          ` // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
}

// ProductItemEditStateRes 商品SKU状态编辑接口
type ProductItemEditStateRes struct {
	ItemId interface{} `json:"item_id"   dc:"商品SKU"`
}

// ProductItemListReq 商品SKU列表接口
type ProductItemListReq struct {
	g.Meta `path:"/manage/pt/productItem/list" tags:"商品SKU" method:"get" summary:"商品SKU列表接口"`
	ml.BaseList

	ItemName    string `json:"item_name"            ` // 副标题(DOT):SKU名称
	ProductId   uint64 `json:"product_id"           ` // 产品编号
	ItemNumber  string `json:"item_number"          ` // SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。
	ItemBarcode string `json:"item_barcode"         ` // 条形码
	ItemEnable  uint   `json:"item_enable"          ` // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
	CategoryId  uint   `json:"category_id"          ` // 商品分类
}

// ProductItemListRes 商品SKU列表接口
type ProductItemListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
