// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreShareCode is the golang structure for table store_share_code.
type StoreShareCode struct {
	ShareCodeId int64       `json:"share_code_id" orm:"share_code_id" ` // 店铺分享链接编码
	StoreId     uint        `json:"store_id"      orm:"store_id"      ` // 店铺编号
	SellerId    int64       `json:"seller_id"     orm:"seller_id"     ` // 用户编号
	Code        string      `json:"code"          orm:"code"          ` // 分享码
	CreatedAt   *gtime.Time `json:"created_at"    orm:"created_at"    ` // 创建时间
	UpdatedAt   *gtime.Time `json:"updated_at"    orm:"updated_at"    ` // 更新时间
	ExpiredAt   *gtime.Time `json:"expired_at"    orm:"expired_at"    ` // 过期时间，0默认不过期
}
