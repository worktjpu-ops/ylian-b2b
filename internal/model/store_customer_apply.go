package model

import (
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 客户列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerCustomerApplyListInput struct {
	ml.BaseList
	TimeRange

	Search       string         `json:"search"  `
	StoreId      uint           `json:"store_id"                  ` // 店铺编号
	BuyerStoreId uint           `json:"buyer_store_id"`             // 采购商编号
	ApplyType    ApplyTypeEnum  `json:"apply_type"`                 // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState   ApplyStateEnum `json:"apply_state"`                // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
}

type BuyerCustomerApplyListOutput struct {
	Items   []*BuyerCustomerApplyVo // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}

type BuyerCustomerApplyVo struct {
	entity.StoreCustomerApply
	SellerStore     *StoreBaseVo `json:"seller_store"  `      // 店铺信息
	SellerStoreInfo *StoreInfoVo `json:"seller_store_info"  ` // 店铺信息
}

type CustomerApplyApplyInput struct {
	StoreId      uint          `json:"store_id"                  ` // 店铺编号
	ApplyType    ApplyTypeEnum `json:"apply_type"  `
	BuyerStoreId uint          `json:"buyer_store_id"           `  //采购商编号
	BuyerId      uint          `json:"buyer_id"                  ` //采购商用户
}

// ---------------------------------------------------------------------------------------------------------------------
// 客户申请：列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerCustomerApplyListInput struct {
	ml.BaseList
	TimeRange

	Search       string         `json:"search"  `
	StoreId      uint           `json:"store_id"`       // 店铺编号
	BuyerStoreId uint           `json:"buyer_store_id"` // 采购商编号
	ApplyType    ApplyTypeEnum  `json:"apply_type"`     // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState   ApplyStateEnum `json:"apply_state"`    // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
}

type SellerCustomerApplyVo struct {
	entity.StoreCustomerApply
	BuyerStore     *StoreBaseVo `json:"buyer_store"`
	BuyerStoreInfo *StoreInfoVo `json:"buyer_store_info"  ` // 店铺信息
}

// SellerCustomerApplyListOutput 店铺列表
type SellerCustomerApplyListOutput struct {
	Items   []*SellerCustomerApplyVo // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}
