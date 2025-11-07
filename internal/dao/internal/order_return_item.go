// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnItemDao is the data access object for table trade_order_return_item.
type OrderReturnItemDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns OrderReturnItemColumns // columns contains all the column names of Table for convenient usage.
}

// OrderReturnItemColumns defines and stores column names for table trade_order_return_item.
type OrderReturnItemColumns struct {
	OrderReturnItemId      string // 编号
	OrderId                string // 订单编号
	ReturnId               string // 退单号
	OrderItemId            string // 订单项目编号
	ItemId                 string // 商品SKU编号
	ProductId              string // 产品编号
	StoreId                string // 店铺编号
	BuyerUserId            string // 买家编号
	BuyerStoreId           string // 买家是否有店铺
	ReturnItemNum          string // 退货商品数量
	ReturnStateId          string // 卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消
	ReturnReasonId         string // 退款理由
	ReturnItemNote         string // 退货申请原因
	ReturnItemStoreRemark  string // 商家备注
	ReturnItemSubtotal     string // 退款总额
	ReturnItemCommisionFee string // 退款佣金总额
	ReturnItemImage        string // 退款凭据(DOT)
	CreatedAt              string //
	UpdatedAt              string //
}

// orderReturnItemColumns holds the columns for table trade_order_return_item.
var orderReturnItemColumns = OrderReturnItemColumns{
	OrderReturnItemId:      "order_return_item_id",
	OrderId:                "order_id",
	ReturnId:               "return_id",
	OrderItemId:            "order_item_id",
	ItemId:                 "item_id",
	ProductId:              "product_id",
	StoreId:                "store_id",
	BuyerUserId:            "buyer_user_id",
	BuyerStoreId:           "buyer_store_id",
	ReturnItemNum:          "return_item_num",
	ReturnStateId:          "return_state_id",
	ReturnReasonId:         "return_reason_id",
	ReturnItemNote:         "return_item_note",
	ReturnItemStoreRemark:  "return_item_store_remark",
	ReturnItemSubtotal:     "return_item_subtotal",
	ReturnItemCommisionFee: "return_item_commision_fee",
	ReturnItemImage:        "return_item_image",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
}

// NewOrderReturnItemDao creates and returns a new DAO object for table data access.
func NewOrderReturnItemDao() *OrderReturnItemDao {
	return &OrderReturnItemDao{
		group:   "trade",
		table:   "trade_order_return_item",
		columns: orderReturnItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderReturnItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderReturnItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderReturnItemDao) Columns() OrderReturnItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderReturnItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderReturnItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderReturnItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
