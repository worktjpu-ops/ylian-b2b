// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ActivityRecord is the golang structure for table activity_record.
type ActivityRecord struct {
	ActRecordId     int64       `json:"act_record_id"     orm:"act_record_id"     ` // 领卡记录编号
	ActId           int64       `json:"act_id"            orm:"act_id"            ` // 权益卡编号
	ActName         string      `json:"act_name"          orm:"act_name"          ` // 权益卡名称
	StoreId         int64       `json:"store_id"          orm:"store_id"          ` // 发放人店铺编号
	UserId          int64       `json:"user_id"           orm:"user_id"           ` // 发放人
	BuyerStoreId    int64       `json:"buyer_store_id"    orm:"buyer_store_id"    ` // 申请人店铺编号
	BuyerId         int64       `json:"buyer_id"          orm:"buyer_id"          ` // 申请人
	State           int64       `json:"state"             orm:"state"             ` // 活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭
	ActValidityType string      `json:"act_validity_type" orm:"act_validity_type" ` // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	ActEndAt        *gtime.Time `json:"act_end_at"        orm:"act_end_at"        ` // 活动结束时间，用于检索
	CreatedAt       *gtime.Time `json:"created_at"        orm:"created_at"        ` //
	UpdatedAt       *gtime.Time `json:"updated_at"        orm:"updated_at"        ` //
}
