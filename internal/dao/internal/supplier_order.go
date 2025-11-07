// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SupplierOrderDao is the data access object for table stock_supplier_order.
type SupplierOrderDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns SupplierOrderColumns // columns contains all the column names of Table for convenient usage.
}

// SupplierOrderColumns defines and stores column names for table stock_supplier_order.
type SupplierOrderColumns struct {
	PriId          string // 自增 id
	OrderId        string // 采购订单编号
	OrderTitle     string // 订单标题
	UserId         string // 操作 id
	StoreId        string // 采购的店铺
	OrderTime      string // 下单时间
	OrderAmount    string // 订单费用
	OrderDiscount  string // 商品优惠
	OtherMoney     string // 其他费用
	SettledAmount  string // 已结算金额
	Enable         string // 是否有效
	State          string // 采购状态:同订单一样
	PayState       string // 付款状态:未付款，部分付款，全部付款
	PayTime        string // 支付时间
	SupplierId     string // 供应商id
	SupplierName   string // 所属供应商
	WarehouseId    string // 仓库 id
	WarehouseState string // 未入库，部分入库，全部入库
	DeliveryTime   string // 交货时间
	CompleteTime   string // 供应商名称
	Province       string // 省份
	City           string // 市
	County         string // 县区
	ProvinceId     string // 省编号
	CityId         string // 市编号
	CountyId       string // 县
	Address        string // 详细地址
	Contact        string // 联系人
	ContactNumber  string // 联系电话
	Remark         string // 备注
	OrderType      string // 订单类型 采购订单10 采购退单 20
	SrcOrderId     string // 来源订单
	CreatedAt      string //
	UpdatedAt      string //
}

// supplierOrderColumns holds the columns for table stock_supplier_order.
var supplierOrderColumns = SupplierOrderColumns{
	PriId:          "pri_id",
	OrderId:        "order_id",
	OrderTitle:     "order_title",
	UserId:         "user_id",
	StoreId:        "store_id",
	OrderTime:      "order_time",
	OrderAmount:    "order_amount",
	OrderDiscount:  "order_discount",
	OtherMoney:     "other_money",
	SettledAmount:  "settled_amount",
	Enable:         "enable",
	State:          "state",
	PayState:       "pay_state",
	PayTime:        "pay_time",
	SupplierId:     "supplier_id",
	SupplierName:   "supplier_name",
	WarehouseId:    "warehouse_id",
	WarehouseState: "warehouse_state",
	DeliveryTime:   "delivery_time",
	CompleteTime:   "complete_time",
	Province:       "province",
	City:           "city",
	County:         "county",
	ProvinceId:     "province_id",
	CityId:         "city_id",
	CountyId:       "county_id",
	Address:        "address",
	Contact:        "contact",
	ContactNumber:  "contact_number",
	Remark:         "remark",
	OrderType:      "order_type",
	SrcOrderId:     "src_order_id",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewSupplierOrderDao creates and returns a new DAO object for table data access.
func NewSupplierOrderDao() *SupplierOrderDao {
	return &SupplierOrderDao{
		group:   "invoicing",
		table:   "stock_supplier_order",
		columns: supplierOrderColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SupplierOrderDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *SupplierOrderDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SupplierOrderDao) Columns() SupplierOrderColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SupplierOrderDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SupplierOrderDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SupplierOrderDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
