package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/utility/core/ml"
)

// BuyerCartTplAddReq 采购模板编辑请求
type BuyerCartTplAddReq struct {
	g.Meta `path:"/shop/storeCartTpl/add" tags:"采购模板" method:"post" summary:"采购模板编辑接口" auth:"res:BuyerCartTpl:c"`

	TplName string `json:"tpl_name"      v:"required|y_cart_tpl_name#请输入采购模板名称"` // 采购模板名称
}

// BuyerCartTplAddRes 采购模板编辑响应
type BuyerCartTplAddRes struct{}

// BuyerCartTplEditReq 采购模板编辑请求
type BuyerCartTplEditReq struct {
	g.Meta `path:"/shop/storeCartTpl/edit" tags:"采购模板" method:"post" summary:"采购模板编辑接口" auth:"res:BuyerCartTpl:u"`

	TplId   int64  `json:"tpl_id"        v:"required#请输入采购模板编号"`                 // 采购模板编号
	TplName string `json:"tpl_name"      v:"required|y_cart_tpl_name#请输入采购模板名称"` // 采购模板名称
}

// BuyerCartTplEditRes 采购模板编辑响应
type BuyerCartTplEditRes struct{}

// BuyerCartTplRemoveReq 采购模板删除请求
type BuyerCartTplRemoveReq struct {
	g.Meta `path:"/shop/storeCartTpl/remove" tags:"采购模板" method:"post" summary:"采购模板删除接口" auth:"res:BuyerCartTpl:d"`

	Ids []int64 `json:"ids" v:"required#请输入采购模板编号"  dc:"采购模板ID"` // 采购模板ID
}

// BuyerCartTplRemoveRes 采购模板删除响应
type BuyerCartTplRemoveRes struct{}

// BuyerCartTplListReq 采购模板列表请求
type BuyerCartTplListReq struct {
	g.Meta `path:"/shop/storeCartTpl/list" tags:"采购模板" method:"get" summary:"采购模板列表接口" auth:"res:BuyerCartTpl:r"`
	ml.BaseList
}

// BuyerCartTplListRes 采购模板列表响应
type BuyerCartTplListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
