package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

// YlPtCategoryAdd 商品分类添加
type YlPtCategoryAdd struct {
	CategoryParentId       uint    `json:"category_parent_id"       `                                     // 分类父编号
	CategoryName           string  `json:"category_name"            v:"required|y_category_name#请输入分类名称"` // 分类名称
	CategoryImage          string  `json:"category_image"           v:"required|url#请输入分类图片"`             // 分类图片
	TypeId                 uint    `json:"type_id"                  `                                     // 类型编号
	CategoryCommissionRate float64 `json:"category_commission_rate" `                                     // 分佣比例
	CategorySort           uint    `json:"category_sort"            `                                     // 排序
	CategoryIsEnable       bool    `json:"category_is_enable"       `                                     // 是否启用(BOOL):0-不显示;1-显示
}

// YlPtCategoryEditReq 商品分类编辑
type YlPtCategoryEditReq struct {
	g.Meta `path:"/manage/pt/productCategory/edit" tags:"商品分类" method:"post" summary:"分类编辑接口" auth:"res:YlProduct:u"`

	CategoryId uint `json:"category_id"             ` // 分类编号
	YlPtCategoryAdd
}

// YlPtCategoryEditRes 商品分类编辑
type YlPtCategoryEditRes struct {
	CategoryId interface{} `json:"category_id"   dc:"商品分类信息"`
}

// YlPtCategoryEditStateReq 商品分类编辑状态
type YlPtCategoryEditStateReq struct {
	g.Meta `path:"/manage/pt/productCategory/editState" tags:"商品分类" method:"post" summary:"分类编辑接口" auth:"res:YlProduct:u"`

	CategoryId       uint `json:"category_id"              ` // 分类编号
	CategoryIsEnable bool `json:"category_is_enable"       ` // 是否启用(BOOL):0-不显示;1-显示
}

// YlPtCategoryEditStateRes 商品分类编辑状态响应
type YlPtCategoryEditStateRes struct {
	CategoryId interface{} `json:"category_id"   dc:"商品分类信息"`
}

// YlPtCategoryAddReq 商品分类添加
type YlPtCategoryAddReq struct {
	g.Meta `path:"/manage/pt/productCategory/add" tags:"商品分类" method:"post" summary:"商品分类添加接口" auth:"res:YlProduct:c"`

	YlPtCategoryAdd
}

// YlPtCategoryRemoveReq 商品分类删除
type YlPtCategoryRemoveReq struct {
	g.Meta     `path:"/manage/pt/productCategory/remove" tags:"商品分类" method:"post" summary:"商品分类删除接口" auth:"res:YlProduct:d"`
	CategoryId []uint `json:"category_id"    dc:"商品分类信息"`
}

// YlPtCategoryRemoveRes 商品分类删除
type YlPtCategoryRemoveRes struct {
}

// YlPtCategoryListReq 商品分类列表
type YlPtCategoryListReq struct {
	g.Meta `path:"/manage/pt/productCategory/list" tags:"商品分类" method:"get" summary:"商品分类列表接口" auth:"res:YlProduct:r"`
	ml.BaseList

	CategoryParentId uint   `json:"category_parent_id"  d:"0"  v:"min:0#分页号码错误"  dc:"分类父编号"`
	CategoryName     string `json:"category_name"  dc:"搜索关键词"`
	CategoryIsEnable bool   `json:"category_is_enable"  dc:"是否启用"`
}

// YlPtCategoryListRes 商品分类列表响应
type YlPtCategoryListRes struct {
	Items   interface{} `json:"items"    dc:"分类列表"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// YlPtCategoryTreeReq 商品分类树
type YlPtCategoryTreeReq struct {
	g.Meta `path:"/manage/pt/productCategory/tree" tags:"商品分类" method:"get" summary:"后台商品分类Tree" auth:"res:YlProduct:r"`

	Search string `json:"search"         v:"y_search"` // 搜索
}

// YlPtCategoryTreeRes 商品分类树响应
type YlPtCategoryTreeRes []*model.CategoryTreeNode

// YlPtCategoryInfoReq 商品分类关联信息
type YlPtCategoryInfoReq struct {
	g.Meta     `path:"/manage/pt/productCategory/info" tags:"商品分类" method:"get" summary:"商品分类关联信息" auth:"res:YlProduct:r"`
	CategoryId interface{} `json:"category_id"    dc:"商品分类信息"`
}

// YlPtCategoryInfoRes 商品分类关联信息响应
type YlPtCategoryInfoRes struct {
	Brands  interface{} `json:"brands"    `  // 品牌列表
	Assists interface{} `json:"assists"    ` // 属性列表
	Specs   interface{} `json:"specs"    `   // 规格列表
}
