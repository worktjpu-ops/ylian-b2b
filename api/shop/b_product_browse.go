package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 商品浏览记录
// ---------------------------------------------------------------------------------------------------------------------

type UserProductBrowseListReq struct {
	g.Meta `path:"/shop/productBrowse/list" tags:"我的足迹" method:"get" summary:"我的足迹接口"  auth:"res:BuyerHistory:r"`

	model.PaginationInput
	model.TimeRange
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"   dc:"排序条件"`
	Sidx string `json:"sidx"  d:"browse_time"  v:"in:browse_time" dc:"排序字段"`
}

type UserProductBrowseListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
