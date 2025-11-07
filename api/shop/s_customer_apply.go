package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 客户申请管理: 列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerApplyListReq struct {
	g.Meta `path:"/shop/customerApply/list" tags:"客户申请管理" method:"get" summary:"客户申请列表接口" auth:"res:SellerCustomerApply:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	Search     string `json:"search"      v:"y_search"`    // 搜索
	ApplyType  string `json:"apply_type"  v:"in:b2s,s2b"`  // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState int    `json:"apply_state" v:"in:10,20,30"` // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
}

type SellerCustomerApplyListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户申请管理: 申请
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerApplyReq struct {
	g.Meta `path:"/shop/customerApply/apply" tags:"客户申请管理" method:"post" summary:"客户申请接口" auth:"res:SellerCustomerApply:u"`

	BuyerStoreId uint `json:"buyer_store_id"          v:"required#请输入客户编号"`
}

type SellerCustomerApplyRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 客户申请管理: 审核
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerApplyAuditReq struct {
	g.Meta `path:"/shop/customerApply/audit" tags:"客户申请管理" method:"post" summary:"客户申请审核接口" auth:"res:SellerCustomerApply:u"`

	ApplyId    int64 `json:"apply_id"                v:"required#请输入申请编号"`          // 申请编号
	ApplyState int   `json:"apply_state"             v:"required|in:20,30#请输入申请状态"` // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
}
type SellerCustomerApplyAuditRes struct{}
