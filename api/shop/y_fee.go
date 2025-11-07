package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 供应商付费服务列表
// ---------------------------------------------------------------------------------------------------------------------

type YStoreFeeListReq struct {
	g.Meta `path:"/shop/fee/list" tags:"付费订阅" method:"get" summary:"供应商付费服务列表" auth:"res:YlFee:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	StoreId []uint `json:"store_id"        `
	Search  string `json:"search"          v:"y_search"` // 搜索
}

type YStoreFeeListRes model.StoreFeeListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 付费服务新增
// ---------------------------------------------------------------------------------------------------------------------

type YFeeConfigDetailReq struct {
	g.Meta `path:"/shop/fee/srv/detail" tags:"付费订阅" method:"get" summary:"付费服务新增" auth:"res:YlFee:r"`

	StoreId uint `json:"store_id"        `
}

type YFeeConfigDetailRes model.FeeSrv

// ---------------------------------------------------------------------------------------------------------------------
// 付费服务新增
// ---------------------------------------------------------------------------------------------------------------------

type YFeeConfigAddReq struct {
	g.Meta `path:"/shop/fee/srv/add" tags:"付费订阅" method:"post" summary:"付费服务新增" auth:"res:YlFee:c"`

	model.FeeSrvAddInput
}

type YFeeConfigAddRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 付费订阅申请审核
// ---------------------------------------------------------------------------------------------------------------------

type YFeeStateReq struct {
	g.Meta `path:"/shop/fee/srv/state" tags:"付费订阅" method:"post" summary:"付费订阅申请审核" auth:"res:YlFee:u"`

	FeeId int64              `json:"fee_id"    v:"required#请输入付费服务编号"`
	State model.FeeStateEnum `json:"state"     v:"required#请输入状态"`
}

type YFeeStateRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 付费服务详情列表
// ---------------------------------------------------------------------------------------------------------------------

type YFeeSrvListReq struct {
	g.Meta `path:"/shop/fee/srv/list" tags:"付费订阅" method:"get" summary:"付费服务详情列表" auth:"res:YlFee:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	StoreId uint   `json:"store_id"        v:"required#请输入供应商编号"`
	SrvId   string `json:"srv_id"          v:"required#请输入服务编号"`
	Search  string `json:"search"          v:"y_search"` // 搜索
}

type YFeeSrvListRes model.StoreFeeSrvListOutput
