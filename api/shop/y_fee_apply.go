package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 付费订阅申请
// ---------------------------------------------------------------------------------------------------------------------

type YFeeApplyAddReq struct {
	g.Meta `path:"/shop/fee/apply/add" tags:"付费订阅" method:"post" summary:"付费订阅申请"`

	model.FeeApplyAddInput
}

type YFeeApplyAddRes struct {
	ApplyId string `json:"apply_id"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 付费订阅申请列表
// ---------------------------------------------------------------------------------------------------------------------

type YFeeApplyListReq struct {
	g.Meta `path:"/shop/fee/apply/list" tags:"付费订阅" method:"get" summary:"付费订阅申请列表"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	StoreId   uint                      `json:"store_id"        v:"required#请输入供应商编号"`
	Search    string                    `json:"search"          v:"y_search"` // 搜索
	State     []model.FeeApplyStateEnum `json:"state"`
	ApplyFrom []model.FeeApplyFromEnum  `json:"apply_from"`
}

type YFeeApplyListRes model.FeeApplyListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 付费订阅申请详情
// ---------------------------------------------------------------------------------------------------------------------

type YFeeApplyDetailReq struct {
	g.Meta `path:"/shop/fee/apply/detail" tags:"付费订阅" method:"get" summary:"付费订阅申请详情"`

	ApplyId string `json:"apply_id"   v:"required#请输入申请编号"`
}

type YFeeApplyDetailRes model.FeeApplyDetail

// ---------------------------------------------------------------------------------------------------------------------
// 付费订阅申请审核
// ---------------------------------------------------------------------------------------------------------------------

type YFeeApplyAuditReq struct {
	g.Meta `path:"/shop/fee/apply/audit" tags:"付费订阅" method:"post" summary:"付费订阅申请审核"`

	ApplyId string                  `json:"apply_id"   v:"required#请输入申请编号"`
	State   model.FeeApplyStateEnum `json:"state"      v:"required#请输入状态"`
}

type YFeeApplyAuditRes struct{}
