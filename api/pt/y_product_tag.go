package pt

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/utility/core/ml"
)

type YlPtTagAdd struct {
	YlPtTagName string      `json:"product_tag_name" v:"required#请输入标签名称" ` // 标签名称
	StoreId     uint        `json:"store_id"         `                      // 店铺编号
	CreateTime  *gtime.Time `json:"create_time"      `                      // 创建时间
	Enable      bool        `json:"enable"          d:"t"`                  // 是否启用
}
type YlPtTagEditReq struct {
	g.Meta `path:"/manage/pt/productTag/edit" tags:"标签管理" method:"post" summary:"标签编辑接口"`

	YlPtTagId uint `json:"product_tag_id"   ` // 标签编号`
	YlPtTagAdd
}

type YlPtTagEditRes struct {
	ProductTagId interface{} `json:"product_tag_id"   dc:"标签信息"`
}

type YlPtTagAddReq struct {
	g.Meta `path:"/manage/pt/productTag/add" tags:"标签管理" method:"post" summary:"标签编辑接口"`

	YlPtTagAdd
}

type YlPtTagRemoveReq struct {
	g.Meta       `path:"/manage/pt/productTag/remove" tags:"标签管理" method:"post" summary:"标签删除接口"`
	ProductTagId uint `json:"product_tag_id"   ` // 标签编号
}

type YlPtTagRemoveRes struct {
}

type YlPtTagListReq struct {
	g.Meta `path:"/manage/pt/productTag/list" tags:"标签管理" method:"get" summary:"标签列表接口"`
	ml.BaseList

	ProductTagId   uint        `json:"product_tag_id"   `              // 标签编号
	ProductTagName string      `json:"product_tag_name" where:"LIKE" ` // 标签名称
	StoreId        uint        `json:"store_id"         `              // 店铺编号
	CreateTime     *gtime.Time `json:"create_time"      `              // 创建时间
}

type YlPtTagListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
