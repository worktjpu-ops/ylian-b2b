package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type AdminIndexYopMerchantReq struct {
	g.Meta `path:"/seller/yop/merchant" tags:"易宝商户" method:"get" summary:"获取易宝商户列表"  auth:"res:YlSellerManager:r"`

	ml.BaseList
	StoreId uint `json:"store_id" v:"required|min:1000#请输入店铺 id"` // 供应商编号
}

type AdminIndexYopMerchantRes model.YopListMerchantOutput

// AdminCreateYopMerchantReq 创建易宝商户
type AdminCreateYopMerchantReq struct {
	g.Meta `path:"/seller/yop/merchant" tags:"易宝商户" method:"post" summary:"创建一个易宝商户"  auth:"res:YlSellerManager:c"`

	StoreId  uint               `json:"store_id" v:"required|min:1000#请输入店铺 id"` // 供应商编号
	UserId   uint               `json:"user_id" d:"0"`
	Merchant *model.YopMerchant `json:"merchant"`
}

type AdminCreateYopMerchantRes struct {
	MerId int64 `json:"mer_id"`
}

type AdminEditYopMerchantReq struct {
	g.Meta `path:"/seller/yop/merchant/{mer_id}" tags:"易宝商户" method:"post" summary:"编辑一个易宝商户"  auth:"res:YlSellerManager:u"`

	StoreId  uint               `json:"store_id" v:"required|min:1000#请输入店铺 id"` // 供应商编号
	MerId    int64              `json:"mer_id" v:"required|min:1#请输入mer id"`
	Merchant *model.YopMerchant `json:"merchant" gorm:"-"`
}

type AdminEditYopMerchantRes struct {
}

type AdminShowYopMerchantReq struct {
	g.Meta `path:"/seller/yop/merchant/{mer_id}" tags:"易宝商户" method:"get" summary:"获取一个易宝商户"  auth:"res:YlSellerManager:r"`

	MerId   int64 `json:"mer_id"`
	StoreId uint  `json:"store_id" v:"required|min:1000#请输入店铺 id"` // 供应商编号
}

type AdminShowYopMerchantRes model.YopDetailMerchantOutput

type AdminSubmitAuditYopMerchantReq struct {
	g.Meta `path:"/seller/yop/merchant/{mer_id}/audit" tags:"易宝商户" method:"post" summary:"提交易宝审核" auth:"res:YlSellerManager:u"`

	MerId   int64 `json:"mer_id" v:"required|min:1#请输入mer id"`
	StoreId uint  `json:"store_id" v:"required|min:1000#请输入店铺 id"` // 供应商编号
}

type AdminSubmitAuditYopMerchantRes struct {
	MerId int64 `json:"mer_id"`
}

type AdminFetchStatusYopMerchantReq struct {
	g.Meta `path:"/seller/yop/merchant/{mer_id}/status" tags:"易宝商户" method:"get" summary:"拉取最新易宝商户状态" auth:"res:YlSellerManager:u"`

	StoreId uint  `json:"store_id" v:"required|min:1000#请输入店铺 id"` // 供应商编号
	MerId   int64 `json:"mer_id" v:"required|min:1#请输入mer id"`
}

type AdminFetchStatusYopMerchantRes struct {
}
