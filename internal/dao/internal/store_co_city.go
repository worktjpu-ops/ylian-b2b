// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreCoCityDao is the data access object for table shop_store_co_city.
type StoreCoCityDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns StoreCoCityColumns // columns contains all the column names of Table for convenient usage.
}

// StoreCoCityColumns defines and stores column names for table shop_store_co_city.
type StoreCoCityColumns struct {
	CoId       string // 合作城市编号
	StoreId    string // 店铺编号
	ProvinceId string // 省编号
	Province   string // 省份
	CityId     string // 市编号
	City       string // 市
	CreatedAt  string //
	UpdatedAt  string //
}

// storeCoCityColumns holds the columns for table shop_store_co_city.
var storeCoCityColumns = StoreCoCityColumns{
	CoId:       "co_id",
	StoreId:    "store_id",
	ProvinceId: "province_id",
	Province:   "province",
	CityId:     "city_id",
	City:       "city",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewStoreCoCityDao creates and returns a new DAO object for table data access.
func NewStoreCoCityDao() *StoreCoCityDao {
	return &StoreCoCityDao{
		group:   "shop",
		table:   "shop_store_co_city",
		columns: storeCoCityColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreCoCityDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreCoCityDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreCoCityDao) Columns() StoreCoCityColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreCoCityDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreCoCityDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreCoCityDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
