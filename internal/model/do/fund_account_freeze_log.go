// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// FundAccountFreezeLog is the golang structure of table pay_fund_account_freeze_log for DAO operations like Where/Data.
type FundAccountFreezeLog struct {
	g.Meta        `orm:"table:pay_fund_account_freeze_log, do:true"`
	LogId         interface{} //
	FreezeId      interface{} // 冻结号
	StoreId       interface{} // 冻结店铺 id
	FundAccountId interface{} // 资金账户 id
	Amount        interface{} // 冻结、解冻金额
	UserId        interface{} // 冻结用户 id
	OperationTime *gtime.Time // 操作时间
	ReferenceId   interface{} // 关联业务单号
	ReferenceType interface{} // 关联业务类型
	RecordId      interface{} // 关联 record_id 记录
	State         interface{} // 状态 10 冻结中 20 已解冻
	Version       interface{} // 乐观锁
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}
