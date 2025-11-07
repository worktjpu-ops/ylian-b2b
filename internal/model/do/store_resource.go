// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// StoreResource is the golang structure of table pay_store_resource for DAO operations like Where/Data.
type StoreResource struct {
	g.Meta                 `orm:"table:pay_store_resource, do:true"`
	StoreId                interface{} // 店铺编号
	CurrencyId             interface{} // 货币编号
	CurrencySymbolLeft     interface{} // 左符号
	UserMoney              interface{} // 用户资金
	UserMoneyFrozen        interface{} // 冻结资金:待结算余额
	UserRechargeCard       interface{} // 充值卡余额
	UserRechargeCardFrozen interface{} // 冻结充值卡:待结算
	UserPoints             interface{} // 积分
	UserPointsFrozen       interface{} // 冻结积分
	UserExp                interface{} // 平台总经验
	UserCredit             interface{} // 可用信用
	UserCreditFrozen       interface{} // 冻结额度
	UserCreditUsed         interface{} // 使用信用
	UserCreditTotal        interface{} // 信用额度
	UserMargin             interface{} // 保证金
	UserRedpack            interface{} // 红包额度
	UserRedpackFrozen      interface{} // 红包冻结额度
	Version                interface{} // 乐观锁
	AccountBookNo          interface{} // 一个 uuid 氢钱包地址
	YopAccountBookNo       interface{} // 易宝氢钱包地址
	YopBalance             interface{} // 易宝氢钱包可用余额
	YopFreezeBalance       interface{} // 易宝氢钱包冻结金额
}
