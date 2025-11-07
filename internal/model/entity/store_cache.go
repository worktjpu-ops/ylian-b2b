// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCache is the golang structure for table store_cache.
type StoreCache struct {
	Key       string      `json:"key"        orm:"key"        ` // 缓存key
	Cache     string      `json:"cache"      orm:"cache"      ` // 缓存数据
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
