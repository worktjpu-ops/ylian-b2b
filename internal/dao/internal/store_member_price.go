// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreMemberPriceDao is the data access object for table shop_store_member_price.
type StoreMemberPriceDao struct {
	table   string                  // table is the underlying table name of the DAO.
	group   string                  // group is the database configuration group name of current DAO.
	columns StoreMemberPriceColumns // columns contains all the column names of Table for convenient usage.
}

// StoreMemberPriceColumns defines and stores column names for table shop_store_member_price.
type StoreMemberPriceColumns struct {
	Id          string // 会员价编号
	StoreId     string // 供应商编号
	TagId       string // 客户标签编号
	ItemId      string // 商品SKU编号
	ProductId   string // 商品S编号
	UnitId      string // 单位编码
	MemberPrice string // 协议价
	CreatedAt   string //
	UpdatedAt   string //
}

// storeMemberPriceColumns holds the columns for table shop_store_member_price.
var storeMemberPriceColumns = StoreMemberPriceColumns{
	Id:          "id",
	StoreId:     "store_id",
	TagId:       "tag_id",
	ItemId:      "item_id",
	ProductId:   "product_id",
	UnitId:      "unit_id",
	MemberPrice: "member_price",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewStoreMemberPriceDao creates and returns a new DAO object for table data access.
func NewStoreMemberPriceDao() *StoreMemberPriceDao {
	return &StoreMemberPriceDao{
		group:   "shop",
		table:   "shop_store_member_price",
		columns: storeMemberPriceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreMemberPriceDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreMemberPriceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreMemberPriceDao) Columns() StoreMemberPriceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreMemberPriceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreMemberPriceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreMemberPriceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
