package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDataDao is the data access object for table trade_order_data.
type OrderDataDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns OrderDataColumns // columns contains all the column names of Table for convenient usage.
}

// OrderDataColumns defines and stores column names for table trade_order_data.
type OrderDataColumns struct {
	OrderId                  string // 订单编号
	OrderDesc                string // 订单描述
	OrderMessage             string // 买家订单留言
	OrderItemAmount          string // 商品总价格/商品金额, 不包含运费
	OrderDiscountAmount      string // 折扣价格/优惠总金额
	OrderAdjustFee           string // 手工调整费用店铺优惠
	OrderPointsFee           string // 积分抵扣费用
	OrderShippingFeeAmount   string // 运费价格/运费金额
	OrderShippingFee         string // 实际运费金额-卖家可修改
	VoucherId                string // 代金券id/优惠券/返现:发放选择使用
	VoucherNumber            string // 代金券编码
	VoucherPrice             string // 代金券面额
	RedpacketId              string // 红包id-平台代金券
	RedpacketNumber          string // 红包编码
	RedpacketPrice           string // 红包面额
	OrderRedpacketPrice      string // 红包抵扣订单金额
	OrderResourceExt1        string // 第二需要支付资源例如积分
	OrderResourceExt2        string // 众宝
	OrderResourceExt3        string // 金宝
	TradePaymentMoney        string // 余额支付
	TradePaymentRechargeCard string // 充值卡支付
	TradePaymentCredit       string // 信用支付
	OrderRefundStatus        string // 退款状态:0-是无退款;1-是部分退款;2-是全部退款
	OrderRefundAmount        string // 退款金额:申请额度
	OrderRefundAgreeAmount   string // 退款金额:同意额度
	OrderRefundAgreeCash     string // 已同意退的现金
	OrderRefundAgreePoints   string // 已退的积分额度
	OrderReturnStatus        string // 退货状态(ENUM):0-是无退货;1-是部分退货;2-是全部退货
	OrderReturnNum           string // 退货数量
	OrderReturnIds           string // 退货单编号s(DOT):冗余
	OrderCommissionFee       string // 平台交易佣金
	OrderCommissionFeeRefund string // 交易佣金-退款
	OrderPointsAdd           string // 订单赠送积分
	OrderCancelIdentity      string // 订单取消者身份(ENUM):1-买家; 2-卖家; 3-系统
	OrderCancelReason        string // 订单取消原因
	OrderCancelTime          string // 订单取消时间
	OrderBpAdd               string // 赠送资源2
	OrderRebate              string // 订单返利
	BuyerMobile              string // 手机号码
	BuyerContacter           string // 联系人
	Version                  string // 版本
	PayDiscountRatio         string // 支付优惠折扣比例，XX折，95%即为95. （1-100）0-255
	PlatformCommissionRatio  string // 颖链平台手续费比例
	EpayCommissionRatio      string // 四方支付平台手续费比例（比如易宝）
	TradeAmount              string // 供应商实收额 = 总金额 - 平台佣金
	RepayAmount              string // 应还金额 = 总金额 - 已退款
	CreatedAt                string // 创建时间
	UpdatedAt                string // 跟新时间
	PrimaryKey               string // 主键
}

// orderDataColumns holds the columns for table trade_order_data.
var orderDataColumns = OrderDataColumns{
	OrderId:                  "order_id",
	OrderDesc:                "order_desc",
	OrderMessage:             "order_message",
	OrderItemAmount:          "order_item_amount",
	OrderDiscountAmount:      "order_discount_amount",
	OrderAdjustFee:           "order_adjust_fee",
	OrderPointsFee:           "order_points_fee",
	OrderShippingFeeAmount:   "order_shipping_fee_amount",
	OrderShippingFee:         "order_shipping_fee",
	VoucherId:                "voucher_id",
	VoucherNumber:            "voucher_number",
	VoucherPrice:             "voucher_price",
	RedpacketId:              "redpacket_id",
	RedpacketNumber:          "redpacket_number",
	RedpacketPrice:           "redpacket_price",
	OrderRedpacketPrice:      "order_redpacket_price",
	OrderResourceExt1:        "order_resource_ext1",
	OrderResourceExt2:        "order_resource_ext2",
	OrderResourceExt3:        "order_resource_ext3",
	TradePaymentMoney:        "trade_payment_money",
	TradePaymentRechargeCard: "trade_payment_recharge_card",
	TradePaymentCredit:       "trade_payment_credit",
	OrderRefundStatus:        "order_refund_status",
	OrderRefundAmount:        "order_refund_amount",
	OrderRefundAgreeAmount:   "order_refund_agree_amount",
	OrderRefundAgreeCash:     "order_refund_agree_cash",
	OrderRefundAgreePoints:   "order_refund_agree_points",
	OrderReturnStatus:        "order_return_status",
	OrderReturnNum:           "order_return_num",
	OrderReturnIds:           "order_return_ids",
	OrderCommissionFee:       "order_commission_fee",
	OrderCommissionFeeRefund: "order_commission_fee_refund",
	OrderPointsAdd:           "order_points_add",
	OrderCancelIdentity:      "order_cancel_identity",
	OrderCancelReason:        "order_cancel_reason",
	OrderCancelTime:          "order_cancel_time",
	OrderBpAdd:               "order_bp_add",
	OrderRebate:              "order_rebate",
	BuyerMobile:              "buyer_mobile",
	BuyerContacter:           "buyer_contacter",
	Version:                  "version",
	PayDiscountRatio:         "pay_discount_ratio",
	PlatformCommissionRatio:  "platform_commission_ratio",
	EpayCommissionRatio:      "epay_commission_ratio",
	CreatedAt:                "created_at",
	UpdatedAt:                "updated_at",
	TradeAmount:              "trade_amount",
	RepayAmount:              "repay_amount",
	PrimaryKey:               "order_id",
}

// NewOrderDataDao creates and returns a new DAO object for table data access.
func NewOrderDataDao() *OrderDataDao {
	return &OrderDataDao{
		group:   "trade",
		table:   "trade_order_data",
		columns: orderDataColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderDataDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderDataDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderDataDao) Columns() OrderDataColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderDataDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderDataDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderDataDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
