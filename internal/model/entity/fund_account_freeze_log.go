// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// FundAccountFreezeLog is the golang structure for table fund_account_freeze_log.
type FundAccountFreezeLog struct {
	LogId         int64       `json:"log_id"          orm:"log_id"          ` //
	FreezeId      string      `json:"freeze_id"       orm:"freeze_id"       ` // 冻结号
	StoreId       int64       `json:"store_id"        orm:"store_id"        ` // 冻结店铺 id
	FundAccountId int64       `json:"fund_account_id" orm:"fund_account_id" ` // 资金账户 id
	Amount        float64     `json:"amount"          orm:"amount"          ` // 冻结、解冻金额
	UserId        int64       `json:"user_id"         orm:"user_id"         ` // 冻结用户 id
	OperationTime *gtime.Time `json:"operation_time"  orm:"operation_time"  ` // 操作时间
	ReferenceId   string      `json:"reference_id"    orm:"reference_id"    ` // 关联业务单号
	ReferenceType int         `json:"reference_type"  orm:"reference_type"  ` // 关联业务类型
	RecordId      int64       `json:"record_id"       orm:"record_id"       ` // 关联 record_id 记录
	State         int         `json:"state"           orm:"state"           ` // 状态 10 冻结中 20 已解冻
	Version       int64       `json:"version"         orm:"version"         ` // 乐观锁
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` //
}
