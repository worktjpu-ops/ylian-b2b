// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreBankCard is the golang structure of table pay_store_bank_card for DAO operations like Where/Data.
type StoreBankCard struct {
	g.Meta                  `orm:"table:pay_store_bank_card, do:true"`
	BankId                  interface{} // 卡编号
	StoreId                 interface{} // 用户编号
	UserId                  interface{} // 操作用户
	CardNo                  interface{} // 自定义账户编码
	BankName                interface{} // 银行名称
	CardName                interface{} // 卡号账户名称
	CardCode                interface{} // 银行卡卡号
	CardAddress             interface{} // 开户支行名称
	CardMobile              interface{} // 银行预留手机号
	ProvinceId              interface{} // 开户省份编号
	CityId                  interface{} // 开户城市编号
	BingTime                *gtime.Time // 银行卡绑定时间
	IsUnbind                interface{} // 是否解绑
	SettlementAccountTypeId interface{} // 账户类别(ENUM):1001-微信;1002-支付宝;1003-现金;1004-银行
	TypeId                  interface{} // 卡的类型编号，online，offline
	IsDefault               interface{} // 用户当前所选默认提现卡
	Enable                  interface{} // 是否可用(BOOL):1-启用;0-禁用
	InitialBalance          interface{} // 初始余额
	Balance                 interface{} // 账户余额
	FrozenBalance           interface{} // 账户冻结余额
	Version                 interface{} // 乐观锁
	CreatedAt               *gtime.Time //
	UpdatedAt               *gtime.Time //
}
