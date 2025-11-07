package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type YSellerIndexStoreReq struct {
	g.Meta `path:"/shop/seller" tags:"供应商管理" method:"get" summary:"供应商管理list接口" auth:"res:YlSellerManager:r"`
	ml.BaseList

	StoreName   string `json:"store_name"  dc:"搜索关键词"`
	TagName     string `json:"tag_name"  dc:"搜索标签关键词"`
	StoreIsOpen *bool  `json:"store_is_open"`

	model.TimeRange
	ActiveUserType string `json:"active_user_type"  where:"EQ"     `
	StoreType      int    `json:"store_type"  d:"2"              ` // 店铺类型: 1-卖家店铺; 11-卖家集团；2-供应商店铺；22-供应商集团
}

type YSellerIndexStoreRes model.StoreManageListOutput

// YSellerEnableStoreReq 启用供应商用户
type YSellerEnableStoreReq struct {
	g.Meta  `path:"/shop/{store_id}/seller/enable" tags:"启用店铺" method:"post" summary:"启用店铺" auth:"res:YlSellerManager:u"`
	StoreId uint `json:"store_id" v:"required#请输入店铺"`
}

type YSellerEnableStoreRes struct {
}

// YSellerDisableStoreReq 禁用供应商用户
type YSellerDisableStoreReq struct {
	g.Meta  `path:"/shop/{store_id}/seller/disable" tags:"禁用店铺" method:"post" summary:"启用店铺" auth:"res:YlSellerManager:u"`
	StoreId uint `json:"store_id" v:"required#请输入店铺"`
}

type YSellerDisableStoreRes struct {
}

// YSellerBindStoreReq 启用供应商用户
type YSellerBindStoreReq struct {
	g.Meta        `path:"/shop/{store_id}/seller/bind" tags:"启用店铺" method:"post" summary:"供应商绑定采购商" auth:"res:YlSellerManager:u"`
	StoreId       uint   `json:"store_id" v:"required#请输入店铺"`
	BuyerStoreIds []uint `json:"buyer_store_ids" v:"required#请输入采购商 id"`
}

type YSellerBindStoreRes struct {
}

type YSellerAuditReq struct {
	g.Meta  `path:"/shop/{store_id}/seller/audit" tags:"启用店铺" method:"post" summary:"供应商绑定采购商" auth:"res:YlSellerManager:u"`
	StoreId uint                 `json:"store_id" v:"required#请输入店铺"`
	State   model.StoreStateEnum `json:"state"`
}

type YSellerAuditRes struct{}

type YSellerAutoAuditReq struct {
	g.Meta          `path:"/shop/{store_id}/seller/auto_audit/toggle" tags:"自动审核采购商" method:"post" summary:"供应商绑定采购商" auth:"res:YlSellerManager:u"`
	StoreId         uint `json:"store_id" v:"required#请输入店铺"`
	IsIsEnableAudit bool `json:"is_is_enable_audit"`
}

type YSellerAutoAuditRes struct{}

type YSellerShowDiscountReq struct {
	g.Meta  `path:"/shop/{store_id}/seller/discount" tags:"活动折扣" method:"get" summary:"活动折扣接口" auth:"res:YlSellerManager:r"`
	StoreId uint `json:"store_id" v:"required#请输入店铺"`
}

type YSellerShowDiscountRes struct {
	CashDiscount float64 `json:"cash_discount"` //折扣信息
}

type YSellerUpdateDiscountReq struct {
	g.Meta `path:"/shop/{store_id}/seller/discount" tags:"活动折扣" method:"post" summary:"设置获取接口" auth:"res:YlSellerManager:u"`

	StoreId       uint    `json:"store_id" v:"required#请输入店铺"`
	CashDiscount  float64 `json:"cash_discount" v:"required|min:0|max:100#请输入店铺"` //折扣信息
	PaymentTypeId uint    `json:"payment_type_id" d:"1302" `                      //折扣
}

type YSellerUpdateDiscountRes struct{}
