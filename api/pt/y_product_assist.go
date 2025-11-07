package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

// start fo front

// YlPtAssistAdd 添加属性
type YlPtAssistAdd struct {
	AssistId   uint   `json:"assist_id"   `     // 辅助属性编号
	AssistName string `json:"assist_name" `     // 辅助属性名称
	CategoryId uint   `json:"category_id"     ` // 所属分类
	TypeId     uint   `json:"type_id"     `     // 所属类型编号
	AssistItem string `json:"assist_item" `     // 辅助属性值(DOT)
	AssistSort uint   `json:"assist_sort" `     // 排序
}

// YlPtAssistEditReq 编辑属性
type YlPtAssistEditReq struct {
	g.Meta `path:"/manage/pt/productAssist/edit" tags:"属性管理" method:"post" summary:"属性编辑接口"`

	AssistId uint `json:"assist_id" dc:"属性编号"     `
	YlPtAssistAdd
}

// YlPtAssistEditRes 编辑属性响应
type YlPtAssistEditRes struct {
	AssistId interface{} `json:"assist_id"   dc:"属性信息"`
}

// YlPtAssistAddReq 添加属性
type YlPtAssistAddReq struct {
	g.Meta `path:"/manage/pt/productAssist/add" tags:"属性管理" method:"post" summary:"属性编辑接口"`

	YlPtAssistAdd
}

// YlPtAssistRemoveReq 删除属性
type YlPtAssistRemoveReq struct {
	g.Meta   `path:"/manage/pt/productAssist/remove" tags:"属性管理" method:"post" summary:"属性删除接口"`
	AssistId uint `json:"assist_id" `
}

// YlPtAssistRemoveRes 删除属性响应
type YlPtAssistRemoveRes struct {
}

// YlPtAssistListReq 属性列表
type YlPtAssistListReq struct {
	g.Meta     `path:"/manage/pt/productAssist/list" tags:"属性管理" method:"get" summary:"属性列表接口"`
	TypeId     uint   `json:"type_id"     ` // 所属类型编号
	AssistName string `json:"assist_name" ` // 辅助属性名称
	AssistId   uint   `json:"assist_id"   ` // 辅助属性编号
	ml.BaseList
}

// YlPtAssistListRes 属性列表响应
type YlPtAssistListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// YlPtAssistTreeReq 属性树形接口
type YlPtAssistTreeReq struct {
	g.Meta `path:"/manage/pt/productAssist/tree" tags:"属性管理" method:"get" summary:"属性树形接口"`
}

// YlPtAssistTreeRes 属性树形接口响应
type YlPtAssistTreeRes []*model.ProductAssistTreeVo

// ---------------------------- 属性项 -------------------------------

// YlPtAssistItemAdd 添加属性项
type YlPtAssistItemAdd struct {
	AssistItemId   uint   `json:"assist_item_id"   ` // 辅助属性编号
	AssistItemName string `json:"assist_item_name" ` // 辅助属性值名称
	AssistId       uint   `json:"assist_id"        ` // 所属属性编号
	AssistItemSort uint   `json:"assist_item_sort" ` // 辅助属性值排序
}

// YlPtAssistItemEditReq 编辑属性项
type YlPtAssistItemEditReq struct {
	g.Meta `path:"/manage/pt/productAssistItem/edit" tags:"属性管理" method:"post" summary:"属性编辑接口"`

	AssistItemId uint `json:"assist_item_id"  dc:"属性编号"     `
	YlPtAssistItemAdd
}

// YlPtAssistItemEditRes 编辑属性项响应
type YlPtAssistItemEditRes struct {
	AssistItemId interface{} `json:"assist_item_id"   dc:"属性信息"`
}

// YlPtAssistItemAddReq 添加属性项
type YlPtAssistItemAddReq struct {
	g.Meta `path:"/manage/pt/productAssistItem/add" tags:"属性管理" method:"post" summary:"属性编辑接口"`

	YlPtAssistItemAdd
}

// YlPtAssistItemRemoveReq 删除属性项
type YlPtAssistItemRemoveReq struct {
	g.Meta       `path:"/manage/pt/productAssistItem/remove" tags:"属性管理" method:"post" summary:"属性删除接口"`
	AssistItemId uint `json:"assist_item_id" v:"required#请输入属性编号"   dc:"属性信息"`
}

// YlPtAssistItemRemoveRes 删除属性项响应
type YlPtAssistItemRemoveRes struct {
}

// YlPtAssistItemListReq 属性项列表
type YlPtAssistItemListReq struct {
	g.Meta         `path:"/manage/pt/productAssistItem/list" tags:"属性管理" method:"get" summary:"属性列表接口"`
	AssistId       uint   `json:"assist_id"        ` // 所属属性编号
	AssistItemId   uint   `json:"assist_item_id"   ` // 辅助属性编号
	AssistItemName string `json:"assist_item_name" ` // 辅助属性值名称
	ml.BaseList
}

// YlPtAssistItemListRes 属性项列表响应
type YlPtAssistItemListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
