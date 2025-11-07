package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ConsumeDepositDao is the data access object for table pay_consume_deposit.
type ConsumeDepositDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns ConsumeDepositColumns // columns contains all the column names of Table for convenient usage.
}

// ConsumeDepositColumns defines and stores column names for table pay_consume_deposit.
type ConsumeDepositColumns struct {
	DepositId               string // 支付流水号
	DepositNo               string // 商城支付编号
	DepositTradeNo          string // 交易订单号:支付宝订单，微信订单号
	DepositOtherTradeNo     string // 其他支付号：易宝订单号
	OrderId                 string // 商户网站唯一订单号(DOT):合并支付则为多个订单号, 没有创建联合支付交易号
	PaymentChannelId        string // 支付渠道
	DepositSubject          string // 商品名称
	DepositPaymentType      string // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	DepositTradeStatus      string // 交易状态
	DepositSellerId         string // 卖家户号:支付宝etc
	DepositSellerEmail      string // 卖家支付账号
	DepositBuyerId          string // 买家支付用户号
	DepositBuyerEmail       string // 买家支付账号
	CurrencyId              string // 货币编号
	CurrencySymbolLeft      string // 左符号
	DepositTotalFee         string // 交易金额
	DepositQuantity         string // 购买数量
	DepositPrice            string // 商品单价
	DepositBody             string // 商品描述
	DepositIsTotalFeeAdjust string // 是否调整总价
	DepositUseCoupon        string // 是否使用红包买家
	DepositDiscount         string // 折扣
	DepositNotifyTime       string // 通知时间
	DepositNotifyType       string // 通知类型，yop 易宝通知
	DepositNotifyContext    string // 通知内容-解密后的
	DepositSignType         string // 签名方式
	DepositSign             string // 签名
	DepositExtraParam       string // 额外参数
	DepositService          string // 交易类型 扫码支付等
	DepositState            string // 支付状态:0-默认; 1-接收正确数据处理完逻辑; 9-异常订单
	DepositAsync            string // 是否同步(BOOL):0-同步; 1-异步回调使用
	DepositReview           string // 收款确认(BOOL):0-未确认;1-已确认
	DepositEnable           string // 是否作废(BOOL):1-正常; 2-作废
	StoreId                 string // 所属店铺:直接交易起作用
	UserId                  string // 所属用户
	ChainId                 string // 所属门店:直接交易起作用
	SubsiteId               string // 所属分站:直接交易起作用
	DepositTime             string // 支付时间
	PrimaryKey              string // 主键
}

// consumeDepositColumns holds the columns for table pay_consume_deposit.
var consumeDepositColumns = ConsumeDepositColumns{
	DepositId:               "deposit_id",
	DepositNo:               "deposit_no",
	DepositTradeNo:          "deposit_trade_no",
	DepositOtherTradeNo:     "deposit_other_trade_no",
	OrderId:                 "order_id",
	PaymentChannelId:        "payment_channel_id",
	DepositSubject:          "deposit_subject",
	DepositPaymentType:      "deposit_payment_type",
	DepositTradeStatus:      "deposit_trade_status",
	DepositSellerId:         "deposit_seller_id",
	DepositSellerEmail:      "deposit_seller_email",
	DepositBuyerId:          "deposit_buyer_id",
	DepositBuyerEmail:       "deposit_buyer_email",
	CurrencyId:              "currency_id",
	CurrencySymbolLeft:      "currency_symbol_left",
	DepositTotalFee:         "deposit_total_fee",
	DepositQuantity:         "deposit_quantity",
	DepositPrice:            "deposit_price",
	DepositBody:             "deposit_body",
	DepositIsTotalFeeAdjust: "deposit_is_total_fee_adjust",
	DepositUseCoupon:        "deposit_use_coupon",
	DepositDiscount:         "deposit_discount",
	DepositNotifyTime:       "deposit_notify_time",
	DepositNotifyType:       "deposit_notify_type",
	DepositNotifyContext:    "deposit_notify_context",
	DepositSignType:         "deposit_sign_type",
	DepositSign:             "deposit_sign",
	DepositExtraParam:       "deposit_extra_param",
	DepositService:          "deposit_service",
	DepositState:            "deposit_state",
	DepositAsync:            "deposit_async",
	DepositReview:           "deposit_review",
	DepositEnable:           "deposit_enable",
	StoreId:                 "store_id",
	UserId:                  "user_id",
	ChainId:                 "chain_id",
	SubsiteId:               "subsite_id",
	DepositTime:             "deposit_time",
	PrimaryKey:              "deposit_id",
}

// NewConsumeDepositDao creates and returns a new DAO object for table data access.
func NewConsumeDepositDao() *ConsumeDepositDao {
	return &ConsumeDepositDao{
		group:   "pay",
		table:   "pay_consume_deposit",
		columns: consumeDepositColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConsumeDepositDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConsumeDepositDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConsumeDepositDao) Columns() ConsumeDepositColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConsumeDepositDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConsumeDepositDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConsumeDepositDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
