// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreProtocolPriceDao is the data access object for table shop_store_protocol_price.
type StoreProtocolPriceDao struct {
	table   string                    // table is the underlying table name of the DAO.
	group   string                    // group is the database configuration group name of current DAO.
	columns StoreProtocolPriceColumns // columns contains all the column names of Table for convenient usage.
}

// StoreProtocolPriceColumns defines and stores column names for table shop_store_protocol_price.
type StoreProtocolPriceColumns struct {
	Id            string // 协议编号
	StoreId       string // 供应商编号
	BuyerStoreId  string // 采购商编号
	ItemId        string // 商品SKU编号
	ProductId     string // 商品S编号
	UnitId        string // 单位标识
	ProtocolPrice string // 协议价
	CreatedAt     string //
	UpdatedAt     string //
}

// storeProtocolPriceColumns holds the columns for table shop_store_protocol_price.
var storeProtocolPriceColumns = StoreProtocolPriceColumns{
	Id:            "id",
	StoreId:       "store_id",
	BuyerStoreId:  "buyer_store_id",
	ItemId:        "item_id",
	ProductId:     "product_id",
	UnitId:        "unit_id",
	ProtocolPrice: "protocol_price",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewStoreProtocolPriceDao creates and returns a new DAO object for table data access.
func NewStoreProtocolPriceDao() *StoreProtocolPriceDao {
	return &StoreProtocolPriceDao{
		group:   "shop",
		table:   "shop_store_protocol_price",
		columns: storeProtocolPriceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreProtocolPriceDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreProtocolPriceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreProtocolPriceDao) Columns() StoreProtocolPriceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreProtocolPriceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreProtocolPriceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreProtocolPriceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
