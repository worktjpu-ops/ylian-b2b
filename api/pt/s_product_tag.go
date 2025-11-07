package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type SellerPtTagAdd struct {
	TagName string `json:"tag_name"`        // 标签名称
	TagSort int    `json:"tag_sort" d:"50"` // 排序
	Enable  bool   `json:"enable"   `       // 是否启用
}
type SellerPtTagEditReq struct {
	g.Meta `path:"/pt/productTag/edit" tags:"标签管理" method:"post" summary:"标签编辑接口" auth:"res:SellerPtTag:u"`

	Id uint `json:"id"   v:"required#请输入标签编号"` // 标签编号`
	SellerPtTagAdd
}

type SellerPtTagEditRes struct{}

type SellerPtTagAddReq struct {
	g.Meta `path:"/pt/productTag/add" tags:"标签管理" method:"post" summary:"标签编辑接口" auth:"res:SellerPtTag:c"`

	SellerPtTagAdd
}

type SellerPtTagRemoveReq struct {
	g.Meta `path:"/pt/productTag/remove" tags:"标签管理" method:"post" summary:"标签删除接口" auth:"res:SellerPtTag:d"`

	Ids []uint `json:"ids"  v:"required#请输入标签编号"` // 标签编号
}

type SellerPtTagRemoveRes struct {
}

type SellerPtTagEnableReq struct {
	g.Meta `path:"/pt/productTag/enable" tags:"标签管理" method:"post" summary:"启用禁用接口" auth:"res:SellerPtTag:c"`

	Ids    []uint `json:"ids"   v:"required#请输入标签编号"` // 标签编号
	Enable bool   `json:"enable"   `                  // 是否启用
}

type SellerPtTagListReq struct {
	g.Meta `path:"/pt/productTag/list" tags:"标签管理" method:"get" summary:"标签列表接口"  auth:"res:SellerPtTag:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"         v:"required|in:created_at"            dc:"排序字段" `

	Search string `json:"search"         v:"y_search"` // 搜索
}

type SellerPtTagListRes model.SellerPtTagOutput
