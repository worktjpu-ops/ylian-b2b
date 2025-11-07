package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreBaseDao is the data access object for table shop_store_base.
type StoreBaseDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns StoreBaseColumns // columns contains all the column names of Table for convenient usage.
}

// StoreBaseColumns defines and stores column names for table shop_store_base.
type StoreBaseColumns struct {
	StoreId                string // 店铺编号
	StoreName              string // 店铺名称
	StoreLogo              string // 店铺logo
	StoreGradeId           string // 店铺等级
	StoreIsSelfsupport     string // 是否自营(ENUM): 1-自营;0-非自营
	StoreType              string // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StoreIsOpen            string // 店铺状态(BOOL):0-关闭;  1-运营中
	StoreCategoryId        string // 店铺分类编号
	StoreLatitude          string // 纬度
	StoreLongitude         string // 经度
	StoreDeliverDistrictId string // 配送区域(DOT)
	StoreCircle            string // 所属商圈(DOT)
	CreatedAt              string //
	UpdatedAt              string //
}

// storeBaseColumns holds the columns for table shop_store_base.
var storeBaseColumns = StoreBaseColumns{
	StoreId:                "store_id",
	StoreName:              "store_name",
	StoreLogo:              "store_logo",
	StoreGradeId:           "store_grade_id",
	StoreIsSelfsupport:     "store_is_selfsupport",
	StoreType:              "store_type",
	StoreIsOpen:            "store_is_open",
	StoreCategoryId:        "store_category_id",
	StoreLatitude:          "store_latitude",
	StoreLongitude:         "store_longitude",
	StoreDeliverDistrictId: "store_deliver_district_id",
	StoreCircle:            "store_circle",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
}

// NewStoreBaseDao creates and returns a new DAO object for table data access.
func NewStoreBaseDao() *StoreBaseDao {
	return &StoreBaseDao{
		group:   "shop",
		table:   "shop_store_base",
		columns: storeBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreBaseDao) Columns() StoreBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
