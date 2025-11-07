// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StocktakingBaseDao is the data access object for table invoicing_stocktaking_base.
type StocktakingBaseDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns StocktakingBaseColumns // columns contains all the column names of Table for convenient usage.
}

// StocktakingBaseColumns defines and stores column names for table invoicing_stocktaking_base.
type StocktakingBaseColumns struct {
	AuditId                string // 库存盘点编号
	WarehouseId            string // 仓库编号
	WarehouseAmount        string // 库存金额
	AuditAmount            string // 盘点金额
	DifferenceProfitAmount string // 盈亏金额
	AuditStatus            string // 审核状态：0-待审核，1-已审核，2-已作废
	AuditRemark            string // 备注
	StoreId                string // 所属店铺
	CreatorUserId          string // 制单人
	AuditUserId            string // 审核人
	CreatedAt              string //
	UpdatedAt              string //
}

// stocktakingBaseColumns holds the columns for table invoicing_stocktaking_base.
var stocktakingBaseColumns = StocktakingBaseColumns{
	AuditId:                "audit_id",
	WarehouseId:            "warehouse_id",
	WarehouseAmount:        "warehouse_amount",
	AuditAmount:            "audit_amount",
	DifferenceProfitAmount: "difference_profit_amount",
	AuditStatus:            "audit_status",
	AuditRemark:            "audit_remark",
	StoreId:                "store_id",
	CreatorUserId:          "creator_user_id",
	AuditUserId:            "audit_user_id",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
}

// NewStocktakingBaseDao creates and returns a new DAO object for table data access.
func NewStocktakingBaseDao() *StocktakingBaseDao {
	return &StocktakingBaseDao{
		group:   "invoicing",
		table:   "invoicing_stocktaking_base",
		columns: stocktakingBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StocktakingBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StocktakingBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StocktakingBaseDao) Columns() StocktakingBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StocktakingBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StocktakingBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StocktakingBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
