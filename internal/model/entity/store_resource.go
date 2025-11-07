// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// StoreResource is the golang structure for table store_resource.
type StoreResource struct {
	StoreId                int64   `json:"store_id"                  orm:"store_id"                  ` // 店铺编号
	CurrencyId             int64   `json:"currency_id"               orm:"currency_id"               ` // 货币编号
	CurrencySymbolLeft     string  `json:"currency_symbol_left"      orm:"currency_symbol_left"      ` // 左符号
	UserMoney              float64 `json:"user_money"                orm:"user_money"                ` // 用户资金
	UserMoneyFrozen        float64 `json:"user_money_frozen"         orm:"user_money_frozen"         ` // 冻结资金:待结算余额
	UserRechargeCard       float64 `json:"user_recharge_card"        orm:"user_recharge_card"        ` // 充值卡余额
	UserRechargeCardFrozen float64 `json:"user_recharge_card_frozen" orm:"user_recharge_card_frozen" ` // 冻结充值卡:待结算
	UserPoints             float64 `json:"user_points"               orm:"user_points"               ` // 积分
	UserPointsFrozen       float64 `json:"user_points_frozen"        orm:"user_points_frozen"        ` // 冻结积分
	UserExp                float64 `json:"user_exp"                  orm:"user_exp"                  ` // 平台总经验
	UserCredit             float64 `json:"user_credit"               orm:"user_credit"               ` // 可用信用
	UserCreditFrozen       float64 `json:"user_credit_frozen"        orm:"user_credit_frozen"        ` // 冻结额度
	UserCreditUsed         float64 `json:"user_credit_used"          orm:"user_credit_used"          ` // 使用信用
	UserCreditTotal        float64 `json:"user_credit_total"         orm:"user_credit_total"         ` // 信用额度
	UserMargin             float64 `json:"user_margin"               orm:"user_margin"               ` // 保证金
	UserRedpack            float64 `json:"user_redpack"              orm:"user_redpack"              ` // 红包额度
	UserRedpackFrozen      float64 `json:"user_redpack_frozen"       orm:"user_redpack_frozen"       ` // 红包冻结额度
	Version                int64   `json:"version"                   orm:"version"                   ` // 乐观锁
	AccountBookNo          string  `json:"account_book_no"           orm:"account_book_no"           ` // 一个 uuid 氢钱包地址
	YopAccountBookNo       string  `json:"yop_account_book_no"       orm:"yop_account_book_no"       ` // 易宝氢钱包地址
	YopBalance             float64 `json:"yop_balance"               orm:"yop_balance"               ` // 易宝氢钱包可用余额
	YopFreezeBalance       float64 `json:"yop_freeze_balance"        orm:"yop_freeze_balance"        ` // 易宝氢钱包冻结金额
}
