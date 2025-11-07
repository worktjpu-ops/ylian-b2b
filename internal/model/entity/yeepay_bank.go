// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// YeepayBank is the golang structure for table yeepay_bank.
type YeepayBank struct {
	BankId    int64       `json:"bank_id"    orm:"bank_id"    ` // 易宝银行总行标识
	BankCode  string      `json:"bank_code"  orm:"bank_code"  ` // 总行编码
	BankName  string      `json:"bank_name"  orm:"bank_name"  ` // 总行名称
	BankShort string      `json:"bank_short" orm:"bank_short" ` // 总行简称
	BankNo    string      `json:"bank_no"    orm:"bank_no"    ` // 总行代号
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
}
