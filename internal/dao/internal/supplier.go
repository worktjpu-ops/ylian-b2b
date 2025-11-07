// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SupplierDao is the data access object for table stock_supplier.
type SupplierDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns SupplierColumns // columns contains all the column names of Table for convenient usage.
}

// SupplierColumns defines and stores column names for table stock_supplier.
type SupplierColumns struct {
	SupplierId         string // 供应商 id
	StoreId            string // 所属店铺
	UserId             string // 创建人
	Name               string // 供应商名称
	Code               string // 供应商编码
	Status             string // 状态（ENUM）10 启用 20 禁用
	ProvinceId         string // 省份 id
	Province           string // 省份名字
	CityId             string // 城市 id
	City               string // 城市名字
	CountyId           string // 区县 id
	County             string // 区县
	Address            string // 详细地址
	Contact            string // 联系人
	ContactNumber      string // 联系电话
	Wechat             string // 微信号
	QqNumber           string // QQ号
	Email              string // 电子邮箱
	IsSupplyAllProduct string // 是否供应所有商品
	SupplyProductCount string // 供应商品数量
	Remark             string // 备注
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
}

// supplierColumns holds the columns for table stock_supplier.
var supplierColumns = SupplierColumns{
	SupplierId:         "supplier_id",
	StoreId:            "store_id",
	UserId:             "user_id",
	Name:               "name",
	Code:               "code",
	Status:             "status",
	ProvinceId:         "province_id",
	Province:           "province",
	CityId:             "city_id",
	City:               "city",
	CountyId:           "county_id",
	County:             "county",
	Address:            "address",
	Contact:            "contact",
	ContactNumber:      "contact_number",
	Wechat:             "wechat",
	QqNumber:           "qq_number",
	Email:              "email",
	IsSupplyAllProduct: "is_supply_all_product",
	SupplyProductCount: "supply_product_count",
	Remark:             "remark",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewSupplierDao creates and returns a new DAO object for table data access.
func NewSupplierDao() *SupplierDao {
	return &SupplierDao{
		group:   "invoicing",
		table:   "stock_supplier",
		columns: supplierColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SupplierDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *SupplierDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SupplierDao) Columns() SupplierColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SupplierDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SupplierDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SupplierDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
