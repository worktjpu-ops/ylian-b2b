package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderItemDao is the data access object for table trade_order_item.
type OrderItemDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns OrderItemColumns // columns contains all the column names of Table for convenient usage.
}

// OrderItemColumns defines and stores column names for table trade_order_item.
type OrderItemColumns struct {
	OrderItemId                  string // 编号
	OrderId                      string // 订单编号
	BuyerId                      string // 买家编号
	BuyerStoreId                 string // 买家店铺编号
	StoreId                      string // 卖家店铺编号
	ProductId                    string // 产品编号
	ProductName                  string // 商品名称
	ItemId                       string // 货品编号
	ItemName                     string // 商品名称
	CategoryId                   string // 分类编号
	ItemCostPrice                string // 成本价
	ItemUnitPrice                string // 商品价格单价
	ItemUnitPoints               string // 资源1单价
	ItemUnitSp                   string // 资源2单价
	OrderItemSalePrice           string // 商品实际成交价单价
	OrderItemQuantity            string // 商品数量
	OrderItemInventoryLock       string // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	OrderItemImage               string // 商品图片
	OrderItemReturnNum           string // 退货数量
	OrderItemReturnSubtotal      string // 退款总额
	OrderItemReturnAgreeAmount   string // 退款金额:同意额度
	OrderItemAmount              string // 商品实际总金额: order_item_sale_price * order_item_quantity
	OrderItemDiscountAmount      string // 优惠金额:只考虑单品的，订单及店铺总活动优惠不影响
	OrderItemAdjustFee           string // 手工调整金额
	OrderItemPointsFee           string // 积分费用
	OrderItemPointsAdd           string // 赠送积分
	OrderItemPaymentAmount       string // 实付金额: order_item_payment_amount =  order_item_amount - order_item_discount_amount - order_item_adjust_fee - order_item_point_fee
	OrderItemEvaluationStatus    string // 评价状态(ENUM): 0-未评价;1-已评价;2-失效评价
	OrderItemCommissionRate      string // 分佣金比例百分比
	OrderItemCommissionFee       string // 佣金
	OrderItemCommissionFeeRefund string // 退款佣金
	PolicyDiscountrate           string // 价格策略折扣率
	OrderItemVoucher             string // 分配优惠券额度
	OrderItemReduce              string // 分配满减额度
	OrderItemNote                string // 备注
	OrderItemFile                string // 订单附件
	OrderItemConfirmFile         string // 商家附件
	OrderItemConfirmStatus       string // 买家确认状态(BOOL):0-为确认;1-已确认
	OrderItemSalerId             string // 单品分销者编号
	ItemSrcId                    string // 分销商品编号
	OrderItemSupplierSync        string // 拆单同步状态(BOOL):0-未同步;1-已同步
	SrcOrderId                   string // 来源订单
	OrderItemReturnAgreeNum      string // 同意退货数量
	UnitId                       string // 单位编码
	Version                      string // 版本
	CreatedAt                    string // 创建时间
	UpdatedAt                    string // 跟新时间
	ReturnStateId                string //售后状态
	PrimaryKey                   string // 主键
}

// orderItemColumns holds the columns for table trade_order_item.
var orderItemColumns = OrderItemColumns{
	OrderItemId:                  "order_item_id",
	OrderId:                      "order_id",
	BuyerId:                      "buyer_id",
	BuyerStoreId:                 "buyer_store_id",
	StoreId:                      "store_id",
	ProductId:                    "product_id",
	ProductName:                  "product_name",
	ItemId:                       "item_id",
	ItemName:                     "item_name",
	CategoryId:                   "category_id",
	ItemCostPrice:                "item_cost_price",
	ItemUnitPrice:                "item_unit_price",
	ItemUnitPoints:               "item_unit_points",
	ItemUnitSp:                   "item_unit_sp",
	OrderItemSalePrice:           "order_item_sale_price",
	OrderItemQuantity:            "order_item_quantity",
	OrderItemInventoryLock:       "order_item_inventory_lock",
	OrderItemImage:               "order_item_image",
	OrderItemReturnNum:           "order_item_return_num",
	OrderItemReturnSubtotal:      "order_item_return_subtotal",
	OrderItemReturnAgreeAmount:   "order_item_return_agree_amount",
	OrderItemAmount:              "order_item_amount",
	OrderItemDiscountAmount:      "order_item_discount_amount",
	OrderItemAdjustFee:           "order_item_adjust_fee",
	OrderItemPointsFee:           "order_item_points_fee",
	OrderItemPointsAdd:           "order_item_points_add",
	OrderItemPaymentAmount:       "order_item_payment_amount",
	OrderItemEvaluationStatus:    "order_item_evaluation_status",
	OrderItemCommissionRate:      "order_item_commission_rate",
	OrderItemCommissionFee:       "order_item_commission_fee",
	OrderItemCommissionFeeRefund: "order_item_commission_fee_refund",
	PolicyDiscountrate:           "policy_discountrate",
	OrderItemVoucher:             "order_item_voucher",
	OrderItemReduce:              "order_item_reduce",
	OrderItemNote:                "order_item_note",
	OrderItemFile:                "order_item_file",
	OrderItemConfirmFile:         "order_item_confirm_file",
	OrderItemConfirmStatus:       "order_item_confirm_status",
	OrderItemSalerId:             "order_item_saler_id",
	ItemSrcId:                    "item_src_id",
	OrderItemSupplierSync:        "order_item_supplier_sync",
	SrcOrderId:                   "src_order_id",
	OrderItemReturnAgreeNum:      "order_item_return_agree_num",
	UnitId:                       "unit_id",
	Version:                      "version",
	CreatedAt:                    "created_at",
	UpdatedAt:                    "updated_at",
	ReturnStateId:                "return_state_id",
	PrimaryKey:                   "order_item_id",
}

// NewOrderItemDao creates and returns a new DAO object for table data access.
func NewOrderItemDao() *OrderItemDao {
	return &OrderItemDao{
		group:   "trade",
		table:   "trade_order_item",
		columns: orderItemColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderItemDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderItemDao) Columns() OrderItemColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderItemDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
