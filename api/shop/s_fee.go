package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 检查是否能够试用pc专业版
// ---------------------------------------------------------------------------------------------------------------------

type SellerFeeConfigCheckUsePcReq struct {
	g.Meta `path:"/shop/fee/checkUsePc" tags:"付费订阅" method:"get" summary:"检查是否能够试用pc专业版" auth:"res:SellerMy:r"`
}

type SellerFeeConfigCheckUsePcRes struct {
	IsCanUse bool `json:"isCanUse"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 付费服务详情列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerFeeSrvListReq struct {
	g.Meta `path:"/shop/fee/srv/list" tags:"付费订阅" method:"get" summary:"付费服务详情列表"  auth:"res:SellerMy:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"         v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"   v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange

	StoreId uint   `json:"store_id"        v:"required#请输入供应商编号"`
	SrvId   string `json:"srv_id"          v:"required#请输入服务编号"`
	Search  string `json:"search"          v:"y_search"` // 搜索
}

type SellerFeeSrvListRes model.StoreFeeSrvListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 付费服务新增
// ---------------------------------------------------------------------------------------------------------------------

type SellerFeeConfigDetailReq struct {
	g.Meta `path:"/shop/fee/srv/detail" tags:"付费订阅" method:"get" summary:"付费服务新增"  auth:"res:SellerMy:r"`
}

type SellerFeeConfigDetailRes model.FeeSrv

// ---------------------------------------------------------------------------------------------------------------------
// 付费服务详情列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerFeeConfigReq struct {
	g.Meta `path:"/shop/fee/config" tags:"付费订阅" method:"get" summary:"获取付费配置" auth:"res:SellerMy:r"`
}

type SellerFeeConfigRes model.PlatformFee
