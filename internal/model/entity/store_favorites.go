// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreFavorites is the golang structure for table store_favorites.
type StoreFavorites struct {
	FStoreId   int64       `json:"f_store_id"   orm:"f_store_id"   ` // 收藏的店铺编号
	FStoreType int         `json:"f_store_type" orm:"f_store_type" ` // 店铺类型(ENUM): 1-采购商; 2-供应商店铺
	StoreId    int64       `json:"store_id"     orm:"store_id"     ` // 店铺编号
	StoreType  int         `json:"store_type" orm:"store_type" `     // 店铺类型(ENUM): 1-采购商; 2-供应商店铺
	UserId     int64       `json:"user_id"      orm:"user_id"      ` // 用户编号
	CreatedAt  *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt  *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 跟新时间

	FStoreName    string `json:"f_store_name"             orm:"-" `  // 店铺名称
	FStoreGradeId uint   `json:"f_store_grade_id"         orm:"-"  ` // 店铺等级
	FStoreLogo    string `json:"f_store_logo"             orm:"-"  ` // 店铺logo
}
