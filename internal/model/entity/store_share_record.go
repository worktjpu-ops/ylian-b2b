// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreShareRecord is the golang structure for table store_share_record.
type StoreShareRecord struct {
	ShareRecordId int64       `json:"share_record_id" orm:"share_record_id" ` // 店铺分享编码
	Code          string      `json:"code"            orm:"code"            ` // 分享码
	StoreId       int64       `json:"store_id"        orm:"store_id"        ` // 店铺编号
	BuyerId       int64       `json:"buyer_id"        orm:"buyer_id"        ` // 用户编号
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` // 更新时间
}
