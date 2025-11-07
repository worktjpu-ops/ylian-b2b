// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StockBillDao is the data access object for table invoicing_stock_bill.
type StockBillDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns StockBillColumns // columns contains all the column names of Table for convenient usage.
}

// StockBillColumns defines and stores column names for table invoicing_stock_bill.
type StockBillColumns struct {
	StockBillId         string // 购货(退货)单编号
	StoreId             string // 所属店铺
	SupplierId          string // 供应商 id
	OrderId             string // 源单号码:一个订单一个出入库记录可以拆单
	BillTypeId          string // 业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单
	TransportTypeId     string // 库存类型(ENUM): TransportTypeId
	WarehouseId         string // 所属仓库
	EmployeeId          string // 经办人
	AdminId             string // 制单人
	StockBillOtherMoney string // 其它金额
	StockBillAmount     string // 单据金额
	StockBillSrcId      string // 关联编号
	State               string // 状态: 10-待审核;20-已审核；30-已删除；40-作废
	StateRemark         string // 状态备注
	BillRemark          string // 单据备注
	StockBillDate       string // 单据日期
	CreatedAt           string //
	UpdatedAt           string //
}

// stockBillColumns holds the columns for table invoicing_stock_bill.
var stockBillColumns = StockBillColumns{
	StockBillId:         "stock_bill_id",
	StoreId:             "store_id",
	OrderId:             "order_id",
	SupplierId:          "supplier_id",
	BillTypeId:          "bill_type_id",
	TransportTypeId:     "transport_type_id",
	WarehouseId:         "warehouse_id",
	EmployeeId:          "employee_id",
	AdminId:             "admin_id",
	StockBillOtherMoney: "stock_bill_other_money",
	StockBillAmount:     "stock_bill_amount",
	StockBillSrcId:      "stock_bill_src_id",
	State:               "state",
	StateRemark:         "state_remark",
	BillRemark:          "bill_remark",
	StockBillDate:       "stock_bill_date",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
}

// NewStockBillDao creates and returns a new DAO object for table data access.
func NewStockBillDao() *StockBillDao {
	return &StockBillDao{
		group:   "invoicing",
		table:   "invoicing_stock_bill",
		columns: stockBillColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StockBillDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StockBillDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StockBillDao) Columns() StockBillColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StockBillDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StockBillDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StockBillDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
