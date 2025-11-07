package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// BuyerCartItemAdd 采购清单详情
type BuyerCartItemAdd struct {
	ProductId    uint64 `json:"product_id"    v:"required#请输入产品编号"  dc:"产品编号"`         // 产品编号
	ItemId       uint64 `json:"item_id"       v:"required#请输入商品编号"  dc:"商品编号"`         // 商品编号
	UnitId       uint64 `json:"unit_id"       v:"required#请输入单位编号" dc:"单位编号"`          //单位编号
	CartQuantity uint64 `json:"cart_quantity" v:"required|min:1#请输入商品数量"  dc:"购买商品数量"` // 购买商品数量
}

// BuyerCartAddReq 采购清单编辑请求
type BuyerCartAddReq struct {
	g.Meta `path:"/shop/storeCart/add" tags:"采购清单" method:"post" summary:"采购清单编辑接口" auth:"res:BuyerCart:c"`

	CartItems []*BuyerCartItemAdd `json:"cart_items" v:"required"  dc:"采购清单"` // 采购清单详情
}

// BuyerCartAddRes 采购清单编辑响应
type BuyerCartAddRes struct{}

// BuyerCartEditReq 采购清单编辑请求
type BuyerCartEditReq struct {
	g.Meta `path:"/shop/storeCart/edit" tags:"采购清单" method:"post" summary:"采购清单编辑接口" auth:"res:BuyerCart:u"`

	CartItems []*BuyerCartItemAdd `json:"cart_items" v:"required"  dc:"采购清单"` // 采购清单详情
}

// BuyerCartEditRes 采购清单编辑响应
type BuyerCartEditRes struct{}

// BuyerCartRemoveReq 采购清单删除请求
type BuyerCartRemoveReq struct {
	g.Meta `path:"/shop/storeCart/remove" tags:"采购清单" method:"post" summary:"采购清单删除接口" auth:"res:BuyerCart:d"`

	ItemIds []uint64 `json:"item_ids" v:"required#请输入商品编号"  dc:"采购清单ID"` // 采购清单ID
}

// BuyerCartRemoveRes 采购清单删除响应
type BuyerCartRemoveRes struct {
}

// BuyerCartListReq 采购清单列表请求
type BuyerCartListReq struct {
	g.Meta `path:"/shop/storeCart/list" tags:"采购清单" method:"get" summary:"采购清单列表接口" auth:"res:BuyerCart:r"`
}

// BuyerCartListRes 采购清单列表响应
type BuyerCartListRes model.StoreCartOutput

// BuyerCartPredictionReq 采购清单预测请求
type BuyerCartPredictionReq struct {
	g.Meta `path:"/shop/storeCart/prediction" tags:"采购清单" method:"get" summary:"采购清单预测接口" auth:"res:BuyerCart:r"`
	model.TimeRange
	Tag string `json:"tag" v:"in:last"`
}

// BuyerCartPredictionRes 采购清单预测响应
type BuyerCartPredictionRes struct {
	CartItems             interface{} `json:"cart_items"    dc:"采购清单预测"`
	LastOrderUserId       uint        `json:"last_order_user_id"                ` // 用户编号
	LastOrderUserNickname string      `json:"last_order_user_nickname"          ` // 用户昵称
	LastOrderCreatedAt    interface{} `json:"last_order_create_at"              ` // 用户昵称
}

// BuyerCartStatReq 采购清单统计
type BuyerCartStatReq struct {
	g.Meta `path:"/shop/storeCart/stat" tags:"采购清单" method:"get" summary:"采购清单统计接口" auth:"res:BuyerCart:r"`
}

// BuyerCartStatRes 采购清单统计
type BuyerCartStatRes model.StoreCartStatOutput
