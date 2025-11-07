package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagListReq struct {
	g.Meta `path:"/shop/tag/list" tags:"标签管理" method:"get" summary:"标签列表接口" auth:"res:SellerTag:r"`

	model.PaginationInput
	Sort     string `json:"sort"  d:"desc"       v:"in:desc,asc" dc:"排序条件"`
	Sidx     string `json:"sidx"  d:"updated_at" v:"in:updated_at" dc:"排序字段"`
	Search   string `json:"search"               v:"y_search"` // 搜索
	TagState int    `json:"tag_state"            v:"in:10,20"` // 标签状态： 10启用中 20已禁用
}

type SellerTagListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 获取绑定客户列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagDetailReq struct {
	g.Meta `path:"/shop/tag" tags:"标签管理" method:"get" summary:"获取标签详情接口" auth:"res:SellerTag:r"`

	TagId uint64 `json:"tag_id"               v:"required#请输入标签编号"`
}

type SellerTagDetailRes model.SellerTagDetail

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 编辑
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagEditReq struct {
	g.Meta `path:"/shop/tag/edit" tags:"标签管理" method:"post" summary:"标签编辑接口" auth:"res:SellerTag:u"`

	TagId         uint64 `json:"tag_id"    v:"required#请输入标签编号"`
	TagName       string `json:"tag_name"  v:"required|y_tag_name#请输入标签名称"`
	BuyerStoreIdS []uint `json:"buyer_store_ids"`
}

type SellerTagEditRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagAddReq struct {
	g.Meta `path:"/shop/tag/add" tags:"标签管理" method:"post" summary:"标签新增接口" auth:"res:SellerTag:c"`

	TagName       string `json:"tag_name"  v:"required|y_tag_name#请输入标签名称"`
	BuyerStoreIdS []uint `json:"buyer_store_ids"`
}

type SellerTagAddRes struct {
	TagId interface{} `json:"tag_id"   dc:"标签信息"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 删除
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagRemoveReq struct {
	g.Meta `path:"/shop/tag/remove" tags:"标签管理" method:"post" summary:"标签删除接口" auth:"res:SellerTag:d"`

	Ids []uint64 `json:"ids"   v:"required|y_max_len:100#请输入标签编号"` // 标签编号
}

type SellerTagRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 状态
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagStateReq struct {
	g.Meta `path:"/shop/tag/state" tags:"标签管理" method:"post" summary:"标签状态接口" auth:"res:SellerTag:u"`

	Ids      []uint64 `json:"ids"        v:"required|y_max_len:100#请输入标签编号"` // 标签编号
	TagState uint     `json:"tag_state"  v:"required|in:10,20#请输入标签状态"`      // 标签状态： 10启用中 20已禁用
}

type SellerTagStateRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 权益类型
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagFreeStateReq struct {
	g.Meta `path:"/shop/tag/freeState" tags:"标签管理" method:"post" summary:"权益类型接口" auth:"res:SellerTag:u"`

	Ids       []uint64            `json:"ids"        v:"required|y_max_len:100#请输入标签编号"` // 标签编号
	FreeState model.FreeStateEnum `json:"free_state" v:"required|in:0,10#请输入是否包邮"`       // 权益类型：0 无；10 包邮
}

type SellerTagFreeStateRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 绑定客户
// ---------------------------------------------------------------------------------------------------------------------

type SellerBindTagToCustomerReq struct {
	g.Meta `path:"/shop/tag/bind" tags:"标签管理" method:"post" summary:"绑定客户接口" auth:"res:SellerCustomer:u"`

	TagIds       []uint64 `json:"tag_ids"                 `
	BuyerStoreId uint     `json:"buyer_store_id"          v:"required#请输入客户编号"`
}

type SellerBindTagToCustomerRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 获取绑定客户列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerTagCustomerReq struct {
	g.Meta `path:"/shop/tag/customer" tags:"标签管理" method:"get" summary:"获取绑定客户列表接口" auth:"res:SellerTag:r"`

	model.PaginationInput
	Sort   string `json:"sort"  d:"desc"       v:"in:desc,asc" dc:"排序条件"`
	Sidx   string `json:"sidx"  d:"updated_at" v:"in:updated_at" dc:"排序字段"`
	Search string `json:"search"               v:"y_search"`
	TagId  uint64 `json:"tag_id"               v:"required#请输入标签编号"`
}

type SellerTagCustomerRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 标签管理: 获取客户标签
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerTagReq struct {
	g.Meta `path:"/shop/customer/tag" tags:"标签管理" method:"get" summary:"获取客户标签接口" auth:"res:SellerCustomer:r"`

	BuyerStoreId uint `json:"buyer_store_id"          v:"required#请输入客户编号"`
}

type SellerCustomerTagRes []*entity.StoreTag
