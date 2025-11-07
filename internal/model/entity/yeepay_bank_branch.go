// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// YeepayBankBranch is the golang structure for table yeepay_bank_branch.
type YeepayBankBranch struct {
	BankId         int64       `json:"bank_id"          orm:"bank_id"          ` // 易宝银行总行标识
	BankName       string      `json:"bank_name"        orm:"bank_name"        ` // 总行名称
	BankNo         string      `json:"bank_no"          orm:"bank_no"          ` // 总行代号
	BankCode       string      `json:"bank_code"        orm:"bank_code"        ` // 总行编码
	BankBranchName string      `json:"bank_branch_name" orm:"bank_branch_name" ` // 支行名称
	BankBranchNo   string      `json:"bank_branch_no"   orm:"bank_branch_no"   ` // 支行代号
	Province       string      `json:"province"         orm:"province"         ` // 省份
	City           string      `json:"city"             orm:"city"             ` // 市
	ProvinceId     int64       `json:"province_id"      orm:"province_id"      ` // 省编号
	CityId         int64       `json:"city_id"          orm:"city_id"          ` // 市编号
	CountyId       int64       `json:"county_id"        orm:"county_id"        ` // 县
	County         string      `json:"county"           orm:"county"           ` // 县区
	CreatedAt      *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
}
