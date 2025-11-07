// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ActivityItemDao is the data access object for table marketing_activity_item.
type ActivityItemDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ActivityItemColumns // columns contains all the column names of Table for convenient usage.
}

// ActivityItemColumns defines and stores column names for table marketing_activity_item.
type ActivityItemColumns struct {
	ActItemId    string // 商品表编号
	StoreId      string // 发放人店铺编号
	UserId       string // 发放人
	ProductId    string // 产品编号
	ItemId       string // 商品编号
	ActId        string // 权益卡编号
	ActTypeId    string // 活动类型编号
	ActTypeKey   string // 权益子类型：SetPrice 指定价格；Discount 打折；Reduce 减价
	ActTypeValue string // 权益子类型值
	CreatedAt    string //
	UpdatedAt    string //
}

// activityItemColumns holds the columns for table marketing_activity_item.
var activityItemColumns = ActivityItemColumns{
	ActItemId:    "act_item_id",
	StoreId:      "store_id",
	UserId:       "user_id",
	ProductId:    "product_id",
	ItemId:       "item_id",
	ActId:        "act_id",
	ActTypeId:    "act_type_id",
	ActTypeKey:   "act_type_key",
	ActTypeValue: "act_type_value",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewActivityItemDao creates and returns a new DAO object for table data access.
func NewActivityItemDao() *ActivityItemDao {
	return &ActivityItemDao{
		group:   "marketing",
		table:   "marketing_activity_item",
		columns: activityItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ActivityItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ActivityItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ActivityItemDao) Columns() ActivityItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ActivityItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ActivityItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ActivityItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
