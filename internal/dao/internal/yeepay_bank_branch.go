// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// YeepayBankBranchDao is the data access object for table sys_yeepay_bank_branch.
type YeepayBankBranchDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns YeepayBankBranchColumns // columns contains all the column names of Table for convenient usage.
}

// YeepayBankBranchColumns defines and stores column names for table sys_yeepay_bank_branch.
type YeepayBankBranchColumns struct {
	BankId         string // 易宝银行总行标识
	BankName       string // 总行名称
	BankNo         string // 总行代号
	BankCode       string // 总行编码
	BankBranchName string // 支行名称
	BankBranchNo   string // 支行代号
	Province       string // 省份
	City           string // 市
	ProvinceId     string // 省编号
	CityId         string // 市编号
	CountyId       string // 县
	County         string // 县区
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
}

// yeepayBankBranchColumns holds the columns for table sys_yeepay_bank_branch.
var yeepayBankBranchColumns = YeepayBankBranchColumns{
	BankId:         "bank_id",
	BankName:       "bank_name",
	BankNo:         "bank_no",
	BankCode:       "bank_code",
	BankBranchName: "bank_branch_name",
	BankBranchNo:   "bank_branch_no",
	Province:       "province",
	City:           "city",
	ProvinceId:     "province_id",
	CityId:         "city_id",
	CountyId:       "county_id",
	County:         "county",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewYeepayBankBranchDao creates and returns a new DAO object for table data access.
func NewYeepayBankBranchDao() *YeepayBankBranchDao {
	return &YeepayBankBranchDao{
		group:   "sys",
		table:   "sys_yeepay_bank_branch",
		columns: yeepayBankBranchColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *YeepayBankBranchDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *YeepayBankBranchDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *YeepayBankBranchDao) Columns() YeepayBankBranchColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *YeepayBankBranchDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *YeepayBankBranchDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *YeepayBankBranchDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
