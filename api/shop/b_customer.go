package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 客户管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerCustomerListReq struct {
	g.Meta `path:"/shop/customer/list" tags:"客户管理" method:"get" summary:"客户管理列表接口" auth:"res:BuyerCustomer:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	Search         string                `json:"search"      v:"y_search"` // 搜索
	BuyerStoreCert []model.StoreCertEnum `json:"buyer_store_cert"`         // 店铺编号
}

type BuyerCustomerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}
