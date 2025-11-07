// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SupplierOrderItemDao is the data access object for table stock_supplier_order_item.
type SupplierOrderItemDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns SupplierOrderItemColumns // columns contains all the column names of Table for convenient usage.
}

// SupplierOrderItemColumns defines and stores column names for table stock_supplier_order_item.
type SupplierOrderItemColumns struct {
	OrderItemId         string // 编号
	OrderId             string // 订单编号
	SupplierId          string // 供应商编号
	StoreId             string // 卖家店铺编号
	ProductId           string // 产品编号
	ProductName         string // 商品名称
	ItemId              string // 货品编号
	ItemName            string // 商品名称
	UnitId              string // 单位
	CategoryId          string // 分类编号
	UnitPrice           string // 商品价格单价
	SalePrice           string // 商品实际成交价单价
	Quantity            string // 商品数量
	SignQuantity        string // 签收入库数量
	SignPendingQuantity string // 待签收数量
	SignSignMoney       string // 商品数量
	ItemImage           string // 商品图片
	ReturnNum           string // 退货数量
	ReturnSubtotal      string // 退款总额
	ReturnAgreeAmount   string // 退款金额:同意额度
	Amount              string // 商品实际总金额: sale_price * quantity
	Remark              string // 备注
	OrderType           string // 订单类型 采购订单10 采购退单 20
	SrcOrderId          string // 来源订单
	ReturnAgreeNum      string // 同意退货数量
	CreatedAt           string //
	UpdatedAt           string //
}

// supplierOrderItemColumns holds the columns for table stock_supplier_order_item.
var supplierOrderItemColumns = SupplierOrderItemColumns{
	OrderItemId:         "order_item_id",
	OrderId:             "order_id",
	SupplierId:          "supplier_id",
	StoreId:             "store_id",
	ProductId:           "product_id",
	ProductName:         "product_name",
	ItemId:              "item_id",
	ItemName:            "item_name",
	UnitId:              "unit_id",
	CategoryId:          "category_id",
	UnitPrice:           "unit_price",
	SalePrice:           "sale_price",
	Quantity:            "quantity",
	SignQuantity:        "sign_quantity",
	SignPendingQuantity: "sign_pending_quantity",
	SignSignMoney:       "sign_sign_money",
	ItemImage:           "item_image",
	ReturnNum:           "return_num",
	ReturnSubtotal:      "return_subtotal",
	ReturnAgreeAmount:   "return_agree_amount",
	Amount:              "amount",
	Remark:              "remark",
	OrderType:           "order_type",
	SrcOrderId:          "src_order_id",
	ReturnAgreeNum:      "return_agree_num",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
}

// NewSupplierOrderItemDao creates and returns a new DAO object for table data access.
func NewSupplierOrderItemDao() *SupplierOrderItemDao {
	return &SupplierOrderItemDao{
		group:   "invoicing",
		table:   "stock_supplier_order_item",
		columns: supplierOrderItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SupplierOrderItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *SupplierOrderItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SupplierOrderItemDao) Columns() SupplierOrderItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SupplierOrderItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SupplierOrderItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SupplierOrderItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
