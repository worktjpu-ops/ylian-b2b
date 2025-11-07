// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCustomerDao is the data access object for table shop_store_customer.
type StoreCustomerDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns StoreCustomerColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCustomerColumns defines and stores column names for table shop_store_customer.
type StoreCustomerColumns struct {
	CustomerId     string // 客户编号
	BuyerStoreId   string // 用户店铺编号
	StoreId        string // 店铺编号
	CustomerSource string // 客户来源：ShareCode 分享码；Create 创建;GroupEffect 集团关联
	ShareCode      string // 分享码
	BuyerId        string // 用户编号
	SellerId       string // 客户创建者
	CreatedAt      string // 创建时间
	UpdatedAt      string // 跟新时间
	SalesManId     string // 业务员
	VisibleScope   string // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享
}

// storeCustomerColumns holds the columns for table shop_store_customer.
var storeCustomerColumns = StoreCustomerColumns{
	CustomerId:     "customer_id",
	BuyerStoreId:   "buyer_store_id",
	StoreId:        "store_id",
	CustomerSource: "customer_source",
	ShareCode:      "share_code",
	BuyerId:        "buyer_id",
	SellerId:       "seller_id",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
	SalesManId:     "salesman_id",
	VisibleScope:   "visible_scope",
}

// NewStoreCustomerDao creates and returns a new DAO object for table data access.
func NewStoreCustomerDao() *StoreCustomerDao {
	return &StoreCustomerDao{
		group:   "shop",
		table:   "shop_store_customer",
		columns: storeCustomerColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCustomerDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCustomerDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCustomerDao) Columns() StoreCustomerColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCustomerDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCustomerDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCustomerDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
