// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCompany is the golang structure for table store_company.
type StoreCompany struct {
	CompanyAssocId int64       `json:"company_assoc_id" orm:"company_assoc_id" ` //
	CompanyStoreId uint        `json:"company_store_id" orm:"company_store_id" ` // 集团编码
	StoreGroupId   int64       `json:"store_group_id"   orm:"store_group_id"   ` // 集团组织编码
	StoreId        uint        `json:"store_id"         orm:"store_id"         ` // 店铺编号
	CreatedAt      *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
}
