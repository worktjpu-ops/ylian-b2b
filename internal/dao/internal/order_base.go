package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderBaseDao is the data access object for table trade_order_base.
type OrderBaseDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns OrderBaseColumns // columns contains all the column names of Table for convenient usage.
}

// OrderBaseColumns defines and stores column names for table trade_order_base.
type OrderBaseColumns struct {
	OrderId            string // 订单编号
	OrderNumber        string // 订单编号
	OrderTime          string // 下单时间
	OrderProductAmount string // 商品原价总和:商品发布原价
	OrderPaymentAmount string // 应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee
	CurrencyId         string // 货币编号
	CurrencySymbolLeft string // 左符号
	BuyerId            string // 买家编号
	BuyerStoreId       string // 店铺编号
	StoreId            string // 店铺编号
	StoreName          string // 店铺名称
	BuyerNickname      string // 买家昵称
	OrderStateId       string // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	CreatedAt          string //
	UpdatedAt          string //
	ReturnStateId      string // 售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）
	SellerId           string // 供应商制单人
	SellerNickname     string // 卖家昵称
	EmployeeId         string // 供应商业务员
	EmployeeNickname   string // 业务员昵称
}

// orderBaseColumns holds the columns for table trade_order_base.
var orderBaseColumns = OrderBaseColumns{
	OrderId:            "order_id",
	OrderNumber:        "order_number",
	OrderTime:          "order_time",
	OrderProductAmount: "order_product_amount",
	OrderPaymentAmount: "order_payment_amount",
	CurrencyId:         "currency_id",
	CurrencySymbolLeft: "currency_symbol_left",
	BuyerId:            "buyer_id",
	BuyerStoreId:       "buyer_store_id",
	StoreId:            "store_id",
	StoreName:          "store_name",
	BuyerNickname:      "buyer_nickname",
	OrderStateId:       "order_state_id",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	ReturnStateId:      "return_state_id",
	SellerId:           "seller_id",
	SellerNickname:     "seller_nickname",
	EmployeeId:         "employee_id",
	EmployeeNickname:   "employee_nickname",
}

// NewOrderBaseDao creates and returns a new DAO object for table data access.
func NewOrderBaseDao() *OrderBaseDao {
	return &OrderBaseDao{
		group:   "trade",
		table:   "trade_order_base",
		columns: orderBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderBaseDao) Columns() OrderBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
