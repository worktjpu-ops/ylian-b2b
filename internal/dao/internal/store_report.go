// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreReportDao is the data access object for table shop_store_report.
type StoreReportDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns StoreReportColumns // columns contains all the column names of Table for convenient usage.
}

// StoreReportColumns defines and stores column names for table shop_store_report.
type StoreReportColumns struct {
	ReportId        string // 自定义报表编号
	ReportName      string // 自定报表名字
	ReportKey       string // 自定义报表key，决定了报表类型和调用函数
	StoreId         string // 店铺编号
	QueryConditions string // 自定义查询条件
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
}

// storeReportColumns holds the columns for table shop_store_report.
var storeReportColumns = StoreReportColumns{
	ReportId:        "report_id",
	ReportName:      "report_name",
	ReportKey:       "report_key",
	StoreId:         "store_id",
	QueryConditions: "query_conditions",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewStoreReportDao creates and returns a new DAO object for table data access.
func NewStoreReportDao() *StoreReportDao {
	return &StoreReportDao{
		group:   "shop",
		table:   "shop_store_report",
		columns: storeReportColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreReportDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreReportDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreReportDao) Columns() StoreReportColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreReportDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreReportDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreReportDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
