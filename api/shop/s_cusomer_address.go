package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

type SellerCustomerAddressEditReq struct {
	g.Meta `path:"/shop/customerAddress/edit" tags:"发货地址" method:"post" summary:"发货地址编辑接口" auth:"res:SellerShippingAddress:u"`

	SsId int64 `json:"ss_id"           v:"required#请输入发货地址编号"` // 发货地址编号`
	StoreAddressAdd
}

type SellerCustomerAddressEditRes struct {
	SsId interface{} `json:"ss_id"   dc:"发货地址信息"`
}

type SellerCustomerAddressAddReq struct {
	g.Meta `path:"/shop/customerAddress/add" tags:"发货地址" method:"post" summary:"发货地址编辑接口" auth:"res:SellerCustomer:c"`

	CustomerId uint `json:"customer_id"  v:"required#请输入客户编号"`
	StoreAddressAdd
}

type SellerCustomerAddressRemoveReq struct {
	g.Meta `path:"/shop/customerAddress/remove" tags:"发货地址" method:"post" summary:"发货地址删除接口" auth:"res:SellerCustomer:d"`

	Ids []int64 `json:"ids"   v:"required#请输入发货地址编号"` // 发货地址编号
}

type SellerCustomerAddressRemoveRes struct {
}

type SellerCustomerAddressListReq struct {
	g.Meta `path:"/shop/customerAddress/list" tags:"发货地址" method:"get" summary:"发货地址列表接口" auth:"res:SellerCustomer:r"`

	model.PaginationInput
	Sort   string `json:"sort"  d:"desc"       v:"in:desc,asc" dc:"排序条件"`
	Sidx   string `json:"sidx"  d:"created_at" v:"in:created_at,ss_is_default" dc:"排序字段"`
	Search string `json:"search"               v:"y_search"` // 搜索

	CustomerId uint `json:"customer_id"  v:"required#请输入客户编号"`
}

type SellerCustomerAddressListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type SellerCustomerAddressReq struct {
	g.Meta `path:"/shop/customerAddress" tags:"发货地址" method:"get" summary:"发货地址列表接口"   auth:"res:SellerCustomer:r"`

	Id string `json:"id" v:"required#请输入发货地址编号"` // 联系人
}

type SellerCustomerAddressRes entity.StoreShippingAddress

type SellerDefaultCustomerAddressReq struct {
	g.Meta `path:"/shop/defaultCustomerAddress" tags:"发货地址" method:"get" summary:"默认发货地址列表接口"   auth:"res:SellerCustomer:r"`

	BuyerStoreId uint `json:"buyer_store_id"  v:"required#请输入客户编号"`
}

type SellerDefaultCustomerAddressRes entity.StoreShippingAddress
