package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/utility/core/ml"
)

type BuyerCartTplItemAdd struct {
	ProductId    int64 `json:"product_id"    v:"required#请输入产品编号"`       // 产品编号
	ItemId       int64 `json:"item_id"       v:"required#请输入商品编号"`       // 商品编号
	CartQuantity int64 `json:"cart_quantity" v:"required|min:1#请输入商品数量"` // 购买商品数量
}

// BuyerCartTplItemAddReq 采购模板详情编辑请求
type BuyerCartTplItemAddReq struct {
	g.Meta `path:"/shop/storeCartTplItem/add" tags:"采购模板" method:"post" summary:"采购模板详情编辑接口" auth:"res:BuyerCartTpl:c"`

	Items []*BuyerCartTplItemAdd `json:"items"    v:"required"`           // 产品编号
	TplId int64                  `json:"tpl_id"   v:"required#请输入采购模板编号"` // 采购模板编号
}

// BuyerCartTplItemAddRes 采购模板详情编辑响应
type BuyerCartTplItemAddRes struct{}

type BuyerCartTplItemEdit struct {
	TplItemId int64 `json:"tpl_item_id"    v:"required#请输入采购模板详情编号"` // 采购模板详情编号
	BuyerCartTplItemAdd
}

// BuyerCartTplItemEditReq 采购模板详情编辑请求
type BuyerCartTplItemEditReq struct {
	g.Meta `path:"/shop/storeCartTplItem/edit" tags:"采购模板" method:"post" summary:"采购模板详情编辑接口" auth:"res:BuyerCartTpl:u"`

	Items []*BuyerCartTplItemEdit `json:"items"        v:"required"`           // 采购模板编号
	TplId int64                   `json:"tpl_id"       v:"required#请输入采购模板编号"` // 采购模板编号
}

// BuyerCartTplItemEditRes 采购模板详情编辑响应
type BuyerCartTplItemEditRes struct{}

// BuyerCartTplItemRemoveReq 采购模板详情删除请求
type BuyerCartTplItemRemoveReq struct {
	g.Meta `path:"/shop/storeCartTplItem/remove" tags:"采购模板" method:"post" summary:"采购模板详情删除接口" auth:"res:BuyerCartTpl:d"`

	Ids []int64 `json:"ids" v:"required#采购模板详情编号"  dc:"采购模板详情ID"` // 采购模板详情ID
}

// BuyerCartTplItemRemoveRes 采购模板详情删除响应
type BuyerCartTplItemRemoveRes struct{}

// BuyerCartTplItemListReq 采购模板详情列表请求
type BuyerCartTplItemListReq struct {
	g.Meta `path:"/shop/storeCartTplItem/list" tags:"采购模板" method:"get" summary:"采购模板详情列表接口" auth:"res:BuyerCartTpl:r"`
	ml.BaseList
}

// BuyerCartTplItemListRes 采购模板详情列表响应
type BuyerCartTplItemListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
