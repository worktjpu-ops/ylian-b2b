package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 采购商视角，合作供应商的申请列表: 列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerCustomerApplySellerListReq struct {
	g.Meta `path:"/shop/customerApply/list" tags:"合作申请" method:"get" summary:"合作供应商申请列表接口" auth:"res:BuyerCustomerApply:r"`
	model.PaginationInput
	Sort       string              `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx       string              `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	ApplyType  model.ApplyTypeEnum `json:"apply_type"  d:"b2s"         v:"in:b2s,s2b"                       dc:"申请类型" ` // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState int                 `json:"apply_state"              dc:"申请状态" `

	Search string `json:"search"      v:"y_search"` // 搜索
}

type BuyerCustomerApplySellerListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type BuyerCustomerApplyApplyReq struct {
	g.Meta `path:"/shop/customerApply/apply" tags:"合作申请" method:"post" summary:"合作供应商申请请求接口" auth:"res:BuyerCustomerApply:u"`

	StoreId int `json:"store_id" dc:"所属店铺编号"` // 所属店铺编号
}

type BuyerCustomerApplyApplyRes struct{}

type BuyerCustomerApplyAuditReq struct {
	g.Meta `path:"/shop/customerApply/audit" tags:"合作申请" method:"post" summary:"合作供应商审核接口" auth:"res:BuyerCustomerApply:u"`

	ApplyId    int64 `json:"apply_id"                v:"required#请输入申请编号"`          // 申请编号
	ApplyState int   `json:"apply_state"             v:"required|in:20,30#请输入申请状态"` // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
}

type BuyerCustomerApplyAuditRes struct{}
