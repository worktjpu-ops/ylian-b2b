package account

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/api/shop"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

type SellerShippingAddressEditReq struct {
	g.Meta `path:"/account/shippingAddress/edit" tags:"发货地址" method:"post" summary:"发货地址编辑接口" auth:"res:SellerMy:u"`

	SsId int64 `json:"ss_id"   v:"required#请输入发货地址编号"` // 发货地址编号`
	shop.StoreAddressAdd
}

type SellerShippingAddressEditRes struct {
	SsId interface{} `json:"ss_id"   dc:"发货地址信息"`
}

type SellerShippingAddressAddReq struct {
	g.Meta `path:"/account/shippingAddress/add" tags:"发货地址" method:"post" summary:"发货地址编辑接口" auth:"res:SellerMy:c"`

	shop.StoreAddressAdd
}

type SellerShippingAddressRemoveReq struct {
	g.Meta `path:"/account/shippingAddress/remove" tags:"发货地址" method:"post" summary:"发货地址删除接口" auth:"res:SellerMy:d"`

	Ids []int64 `json:"ids"   v:"required#请输入发货地址编号"` // 发货地址编号
}

type SellerShippingAddressRemoveRes struct {
}

type SellerShippingAddressListReq struct {
	g.Meta `path:"/account/shippingAddress/list" tags:"发货地址" method:"get" summary:"发货地址列表接口" auth:"res:SellerMy:r"`

	model.PaginationInput
	Sort   string `json:"sort"  d:"desc"        v:"in:desc,asc" dc:"排序条件"`
	Sidx   string `json:"sidx"  d:"created_at" v:"in:created_at,ss_is_default" dc:"排序字段"`
	Search string `json:"search"               v:"y_search"` // 搜索
}

type SellerShippingAddressListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type SellerShippingAddressReq struct {
	g.Meta `path:"/account/shippingAddress" tags:"发货地址" method:"get" summary:"发货地址列表接口"   auth:"res:SellerMy:r"`

	Id string `json:"id" v:"required#请输入发货地址编号"` // 联系人
}

type SellerShippingAddressRes entity.StoreShippingAddress

type SellerDefaultShippingAddressReq struct {
	g.Meta `path:"/account/defaultShippingAddress" tags:"发货地址" method:"get" summary:"默认发货地址列表接口"   auth:"res:SellerMy:r"`
}

type SellerDefaultShippingAddressRes entity.StoreShippingAddress
