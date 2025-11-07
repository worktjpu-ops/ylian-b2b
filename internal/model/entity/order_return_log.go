// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderReturnLog is the golang structure for table order_return_log.
type OrderReturnLog struct {
	ReturnLogId   int64       `json:"return_log_id"   orm:"return_log_id"   ` // 售后日志ID
	OrderId       string      `json:"order_id"        orm:"order_id"        ` // 订单ID
	ReturnId      string      `json:"return_id"       orm:"return_id"       ` // 申请的return ID
	ServiceTypeId int         `json:"service_type_id" orm:"service_type_id" ` // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	StoreType     int         `json:"store_type"      orm:"store_type"      ` // 店铺类型
	StoreId       int64       `json:"store_id"        orm:"store_id"        ` // 店铺ID
	UserId        int64       `json:"user_id"         orm:"user_id"         ` // 用户ID
	ApplyState    int         `json:"apply_state"     orm:"apply_state"     ` // 申请状态，10 申请中; 20 已同意; 30 已拒绝
	AuditRemark   string      `json:"audit_remark"    orm:"audit_remark"    ` // 审核备注内容
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
}
