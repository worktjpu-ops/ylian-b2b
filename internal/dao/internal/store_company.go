// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCompanyDao is the data access object for table shop_store_company.
type StoreCompanyDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns StoreCompanyColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCompanyColumns defines and stores column names for table shop_store_company.
type StoreCompanyColumns struct {
	CompanyAssocId string //
	CompanyStoreId string // 集团编码
	StoreGroupId   string // 集团组织编码
	StoreId        string // 店铺编号
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
}

// storeCompanyColumns holds the columns for table shop_store_company.
var storeCompanyColumns = StoreCompanyColumns{
	CompanyAssocId: "company_assoc_id",
	CompanyStoreId: "company_store_id",
	StoreGroupId:   "store_group_id",
	StoreId:        "store_id",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewStoreCompanyDao creates and returns a new DAO object for table data access.
func NewStoreCompanyDao() *StoreCompanyDao {
	return &StoreCompanyDao{
		group:   "shop",
		table:   "shop_store_company",
		columns: storeCompanyColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCompanyDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCompanyDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCompanyDao) Columns() StoreCompanyColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCompanyDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCompanyDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCompanyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
