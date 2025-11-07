// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreBankCard is the golang structure for table store_bank_card.
type StoreBankCard struct {
	BankId                  int64       `json:"bank_id"                    orm:"bank_id"                    ` // 卡编号
	StoreId                 uint        `json:"store_id"                   orm:"store_id"                   ` // 用户编号
	UserId                  uint        `json:"user_id"                    orm:"user_id"                    ` // 操作用户
	CardNo                  string      `json:"card_no"                    orm:"card_no"                    ` // 自定义账户编码
	BankName                string      `json:"bank_name"                  orm:"bank_name"                  ` // 银行名称
	CardName                string      `json:"card_name"                  orm:"card_name"                  ` // 卡号账户名称
	CardCode                string      `json:"card_code"                  orm:"card_code"                  ` // 银行卡卡号
	CardAddress             string      `json:"card_address"               orm:"card_address"               ` // 开户支行名称
	CardMobile              string      `json:"card_mobile"                orm:"card_mobile"                ` // 银行预留手机号
	ProvinceId              int64       `json:"province_id"                orm:"province_id"                ` // 开户省份编号
	CityId                  int64       `json:"city_id"                    orm:"city_id"                    ` // 开户城市编号
	BingTime                *gtime.Time `json:"bing_time"                  orm:"bing_time"                  ` // 银行卡绑定时间
	IsUnbind                bool        `json:"is_unbind"                  orm:"is_unbind"                  ` // 是否解绑
	SettlementAccountTypeId int         `json:"settlement_account_type_id" orm:"settlement_account_type_id" ` // 账户类别(ENUM):1001-微信;1002-支付宝;1003-现金;1004-银行
	TypeId                  string      `json:"type_id"                    orm:"type_id"                    ` // 卡的类型编号，online，offline
	IsDefault               bool        `json:"is_default"                 orm:"is_default"                 ` // 用户当前所选默认提现卡
	Enable                  bool        `json:"enable"                     orm:"enable"                     ` // 是否可用(BOOL):1-启用;0-禁用
	InitialBalance          float64     `json:"initial_balance"            orm:"initial_balance"            ` // 初始余额
	Balance                 float64     `json:"balance"                    orm:"balance"                    ` // 账户余额
	FrozenBalance           float64     `json:"frozen_balance"             orm:"frozen_balance"             ` // 账户冻结余额
	Version                 int64       `json:"version"                    orm:"version"                    ` // 乐观锁
	CreatedAt               *gtime.Time `json:"created_at"                 orm:"created_at"                 ` //
	UpdatedAt               *gtime.Time `json:"updated_at"                 orm:"updated_at"                 ` //
}
