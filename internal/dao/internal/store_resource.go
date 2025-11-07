// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreResourceDao is the data access object for table pay_store_resource.
type StoreResourceDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreResourceColumns // columns contains all the column names of Table for convenient usage.
}

// StoreResourceColumns defines and stores column names for table pay_store_resource.
type StoreResourceColumns struct {
	StoreId                string // 店铺编号
	CurrencyId             string // 货币编号
	CurrencySymbolLeft     string // 左符号
	UserMoney              string // 用户资金
	UserMoneyFrozen        string // 冻结资金:待结算余额
	UserRechargeCard       string // 充值卡余额
	UserRechargeCardFrozen string // 冻结充值卡:待结算
	UserPoints             string // 积分
	UserPointsFrozen       string // 冻结积分
	UserExp                string // 平台总经验
	UserCredit             string // 可用信用
	UserCreditFrozen       string // 冻结额度
	UserCreditUsed         string // 使用信用
	UserCreditTotal        string // 信用额度
	UserMargin             string // 保证金
	UserRedpack            string // 红包额度
	UserRedpackFrozen      string // 红包冻结额度
	Version                string // 乐观锁
	AccountBookNo          string // 一个 uuid 氢钱包地址
	YopAccountBookNo       string // 易宝氢钱包地址
	YopBalance             string // 易宝氢钱包可用余额
	YopFreezeBalance       string // 易宝氢钱包冻结金额
}

// storeResourceColumns holds the columns for table pay_store_resource.
var storeResourceColumns = StoreResourceColumns{
	StoreId:                "store_id",
	CurrencyId:             "currency_id",
	CurrencySymbolLeft:     "currency_symbol_left",
	UserMoney:              "user_money",
	UserMoneyFrozen:        "user_money_frozen",
	UserRechargeCard:       "user_recharge_card",
	UserRechargeCardFrozen: "user_recharge_card_frozen",
	UserPoints:             "user_points",
	UserPointsFrozen:       "user_points_frozen",
	UserExp:                "user_exp",
	UserCredit:             "user_credit",
	UserCreditFrozen:       "user_credit_frozen",
	UserCreditUsed:         "user_credit_used",
	UserCreditTotal:        "user_credit_total",
	UserMargin:             "user_margin",
	UserRedpack:            "user_redpack",
	UserRedpackFrozen:      "user_redpack_frozen",
	Version:                "version",
	AccountBookNo:          "account_book_no",
	YopAccountBookNo:       "yop_account_book_no",
	YopBalance:             "yop_balance",
	YopFreezeBalance:       "yop_freeze_balance",
}

// NewStoreResourceDao creates and returns a new DAO object for table data access.
func NewStoreResourceDao() *StoreResourceDao {
	return &StoreResourceDao{
		group:   "pay",
		table:   "pay_store_resource",
		columns: storeResourceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreResourceDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreResourceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreResourceDao) Columns() StoreResourceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreResourceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreResourceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreResourceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
