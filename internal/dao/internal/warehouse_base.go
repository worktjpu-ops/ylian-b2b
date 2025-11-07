package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// WarehouseBaseDao is the data access object for table invoicing_warehouse_base.
type WarehouseBaseDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns WarehouseBaseColumns // columns contains all the column names of Table for convenient usage.
}

// WarehouseBaseColumns defines and stores column names for table invoicing_warehouse_base.
type WarehouseBaseColumns struct {
	Id           string // 仓库编号
	Number       string // 仓库编号
	Name         string // 仓库名称
	TypeId       string // 仓库类型编号
	Enable       string // 仓库是否启用(BOOL):0-禁用;1-启用
	IsDefault    string // 仓库是否默认(BOOL):0-非默认;1-默认仓库
	ProvinceId   string // 省份 id
	Province     string // 省份名字
	CityId       string // 城市 id
	City         string // 城市名字
	CountyId     string // 区县 id
	County       string // 区县
	Address      string // 详细地址
	Contact      string // 仓库联系人
	Phone        string // 仓库联系方式
	DeliveryType string // 发货属性(ENUM):1-发货仓库; 0-备货仓库
	DeliveryIds  string // 备货仓库编号(DOT)如果为发货仓库绑定的备货仓库编号
	StoreId      string // 所属店铺
}

// warehouseBaseColumns holds the columns for table invoicing_warehouse_base.
var warehouseBaseColumns = WarehouseBaseColumns{
	Id:           "id",
	Number:       "number",
	Name:         "name",
	TypeId:       "type_id",
	Enable:       "enable",
	IsDefault:    "is_default",
	ProvinceId:   "province_id",
	Province:     "province",
	CityId:       "city_id",
	City:         "city",
	CountyId:     "county_id",
	County:       "county",
	Address:      "address",
	Contact:      "contact",
	Phone:        "phone",
	DeliveryType: "delivery_type",
	DeliveryIds:  "delivery_ids",
	StoreId:      "store_id",
}

// NewWarehouseBaseDao creates and returns a new DAO object for table data access.
func NewWarehouseBaseDao() *WarehouseBaseDao {
	return &WarehouseBaseDao{
		group:   "invoicing",
		table:   "invoicing_warehouse_base",
		columns: warehouseBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *WarehouseBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *WarehouseBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *WarehouseBaseDao) Columns() WarehouseBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *WarehouseBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *WarehouseBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *WarehouseBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
