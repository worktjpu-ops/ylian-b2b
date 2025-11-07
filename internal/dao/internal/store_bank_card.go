// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreBankCardDao is the data access object for table pay_store_bank_card.
type StoreBankCardDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreBankCardColumns // columns contains all the column names of Table for convenient usage.
}

// StoreBankCardColumns defines and stores column names for table pay_store_bank_card.
type StoreBankCardColumns struct {
	BankId                  string // 卡编号
	StoreId                 string // 用户编号
	UserId                  string // 操作用户
	CardNo                  string // 自定义账户编码
	BankName                string // 银行名称
	CardName                string // 卡号账户名称
	CardCode                string // 银行卡卡号
	CardAddress             string // 开户支行名称
	CardMobile              string // 银行预留手机号
	ProvinceId              string // 开户省份编号
	CityId                  string // 开户城市编号
	BingTime                string // 银行卡绑定时间
	IsUnbind                string // 是否解绑
	SettlementAccountTypeId string // 账户类别(ENUM):1001-微信;1002-支付宝;1003-现金;1004-银行
	TypeId                  string // 卡的类型编号，online，offline
	IsDefault               string // 用户当前所选默认提现卡
	Enable                  string // 是否可用(BOOL):1-启用;0-禁用
	InitialBalance          string // 初始余额
	Balance                 string // 账户余额
	FrozenBalance           string // 账户冻结余额
	Version                 string // 乐观锁
	CreatedAt               string //
	UpdatedAt               string //
}

// storeBankCardColumns holds the columns for table pay_store_bank_card.
var storeBankCardColumns = StoreBankCardColumns{
	BankId:                  "bank_id",
	StoreId:                 "store_id",
	UserId:                  "user_id",
	CardNo:                  "card_no",
	BankName:                "bank_name",
	CardName:                "card_name",
	CardCode:                "card_code",
	CardAddress:             "card_address",
	CardMobile:              "card_mobile",
	ProvinceId:              "province_id",
	CityId:                  "city_id",
	BingTime:                "bing_time",
	IsUnbind:                "is_unbind",
	SettlementAccountTypeId: "settlement_account_type_id",
	TypeId:                  "type_id",
	IsDefault:               "is_default",
	Enable:                  "enable",
	InitialBalance:          "initial_balance",
	Balance:                 "balance",
	FrozenBalance:           "frozen_balance",
	Version:                 "version",
	CreatedAt:               "created_at",
	UpdatedAt:               "updated_at",
}

// NewStoreBankCardDao creates and returns a new DAO object for table data access.
func NewStoreBankCardDao() *StoreBankCardDao {
	return &StoreBankCardDao{
		group:   "pay",
		table:   "pay_store_bank_card",
		columns: storeBankCardColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreBankCardDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreBankCardDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreBankCardDao) Columns() StoreBankCardColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreBankCardDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreBankCardDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreBankCardDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
