package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 分组添加，编辑
// ---------------------------------------------------------------------------------------------------------------------

// SellerPtGroupAdd 商品分组添加
type SellerPtGroupAdd struct {
	GroupParentId uint   `json:"group_parent_id"       `                                  // 分组父编号
	GroupName     string `json:"group_name"            v:"required|y_group_name#请输入分组名称"` // 分组名称
	GroupImage    string `json:"group_image"           v:"url"`                           // 分组图片
	GroupSort     uint   `json:"group_sort"            `                                  // 排序
	GroupIsEnable bool   `json:"group_is_enable"       `                                  // 是否启用(BOOL):0-不显示;1-显示
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分组编辑
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGroupEditReq struct {
	g.Meta `path:"/pt/productGroup/edit" tags:"商品分组" method:"post" summary:"分组编辑接口" auth:"res:SellerPtGroup:u"`

	GroupId uint `json:"group_id"              v:"required|min:1#请输入分组编号"` // 分组编号
	SellerPtGroupAdd
}

// SellerPtGroupEditRes 商品分组编辑
type SellerPtGroupEditRes struct{}

// SellerPtGroupAddReq 商品分组添加
type SellerPtGroupAddReq struct {
	g.Meta `path:"/pt/productGroup/add" tags:"商品分组" method:"post" summary:"商品分组添加接口" auth:"res:SellerPtGroup:c"`

	SellerPtGroupAdd
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分组编辑状态
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGroupEditStateReq struct {
	g.Meta `path:"/pt/productGroup/editState" tags:"商品分组" method:"post" summary:"分组编辑接口" auth:"res:SellerPtGroup:u"`

	GroupId       int64 `json:"group_id"              v:"required|min:1#请输入分组编号"` // 分组编号
	GroupIsEnable bool  `json:"group_is_enable"       `                           // 是否启用(BOOL):0-不显示;1-显示
}
type SellerPtGroupEditStateRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分组编辑排序
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGroupEditSortReq struct {
	g.Meta `path:"/pt/productGroup/editSort" tags:"商品分组" method:"post" summary:"分组编辑接口" auth:"res:SellerPtGroup:u"`

	GroupId   int64 `json:"group_id"              v:"required|min:1#请输入分组编号"` // 分组编号
	GroupSort int   `json:"group_sort"            v:"max:10000000#排序值不能超过10000000"`
}
type SellerPtGroupEditSortRes struct{}

type SellerPtGroupEditUpReq struct {
	g.Meta `path:"/pt/productGroup/up" tags:"商品分组" method:"post" summary:"分组编辑接口" auth:"res:SellerPtGroup:u"`

	GroupId int64 `json:"group_id"              v:"required|min:1#请输入分组编号"` // 分组编号
}
type SellerPtGroupEditDownReq struct {
	g.Meta `path:"/pt/productGroup/down" tags:"商品分组" method:"post" summary:"分组编辑接口" auth:"res:SellerPtGroup:u"`

	GroupId int64 `json:"group_id"              v:"required|min:1#请输入分组编号"` // 分组编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分组删除
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGroupRemoveReq struct {
	g.Meta `path:"/pt/productGroup/remove" tags:"商品分组" method:"post" summary:"商品分组删除接口" auth:"res:SellerPtGroup:d"`

	GroupId []int64 `json:"group_id" v:"required#请输入商品分组编号"   dc:"商品分组信息"`
}
type SellerPtGroupRemoveRes struct {
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品分组列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGroupListReq struct {
	g.Meta `path:"/pt/productGroup/list" tags:"商品分组" method:"get" summary:"商品分组列表接口" auth:"res:SellerPtGroup:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"           v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"     v:"required|in:created_at"            dc:"排序字段" `

	GroupParentId uint   `json:"group_parent_id"  d:"0"        v:"min:0#分页号码错误"  dc:"分组父编号"`
	Search        string `json:"search"      v:"y_search"` // 搜索
	GroupIsEnable bool   `json:"group_is_enable"                               dc:"是否启用"`
}

// SellerPtGroupListRes 商品分组列表响应
type SellerPtGroupListRes struct {
	Items   interface{} `json:"items"    dc:"分组列表"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 分组树
// ---------------------------------------------------------------------------------------------------------------------

// SellerPtGroupTreeReq 商品分组树
type SellerPtGroupTreeReq struct {
	g.Meta `path:"/pt/productGroup/tree" tags:"商品分组" method:"get" summary:"后台商品分组Tree" auth:"res:SellerPtGroup:r"`

	Search string `json:"search"         v:"y_search"` // 搜索
}

// SellerPtGroupTreeRes 商品分组树响应
type SellerPtGroupTreeRes []*model.GroupTreeNode

// ---------------------------------------------------------------------------------------------------------------------
// 分组树
// ---------------------------------------------------------------------------------------------------------------------

type SellerPtGroupParentReq struct {
	g.Meta `path:"/pt/productGroup/tree/parent" tags:"商品分组" method:"get" summary:"后台商品分组Tree" auth:"res:SellerPtGroup:r"`

	GroupId int64 `json:"group_id" v:"required#请输入商品分组编号"   dc:"商品分组信息"`
}

type SellerPtGroupParentRes []*entity.ProductGroup
