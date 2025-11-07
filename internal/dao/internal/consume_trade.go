package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ConsumeTradeDao is the data access object for table pay_consume_trade.
type ConsumeTradeDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ConsumeTradeColumns // columns contains all the column names of Table for convenient usage.
}

// ConsumeTradeColumns defines and stores column names for table pay_consume_trade.
type ConsumeTradeColumns struct {
	ConsumeTradeId           string // 交易订单编号
	TradeTitle               string // 标题
	OrderId                  string // 商户订单编号
	BuyerId                  string // 买家编号
	BuyerStoreId             string // 买家是否有店铺
	StoreId                  string // 店铺编号
	SubsiteId                string // 所属分站:0-总站
	SellerId                 string // 卖家编号
	ChainId                  string // 门店编号
	TradeIsPaid              string // 支付状态
	TradeTypeId              string // 交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金;
	PaymentChannelId         string // 支付渠道
	TradeModeId              string // 交易模式(ENUM):1-担保交易;  2-直接交易
	RechargeLevelId          string // 充值编号
	CurrencyId               string // 货币编号
	CurrencySymbolLeft       string // 左符号
	OrderPaymentAmount       string // 总付款额度: trade_payment_amount + trade_payment_money + trade_payment_recharge_card + trade_payment_points
	OrderCommissionFee       string // 平台交易佣金
	TradePaymentAmount       string // 实付金额:在线支付金额,此为订单默认需要支付额度。
	TradePaymentMoney        string // 余额支付
	TradePaymentRechargeCard string // 充值卡余额支付
	TradePaymentPoints       string // 积分支付
	TradePaymentSp           string // 众宝支付
	TradePaymentCredit       string // 信用支付
	TradePaymentRedpack      string // 红包支付
	TradeDiscount            string // 折扣优惠
	TradeAmount              string // 总额虚拟:trade_order_amount + trade_discount
	TradeDesc                string // 描述
	TradeRemark              string // 备注
	TradeCreateTime          string // 创建时间
	TradePaidTime            string // 付款时间
	TradeDelete              string // 是否删除
	Version                  string // 版本
	PaymentTime              string // 支付时间
	CreatedAt                string // 创建时间
	UpdatedAt                string // 更新时间
	PrimaryKey               string // 主键
}

// consumeTradeColumns holds the columns for table pay_consume_trade.
var consumeTradeColumns = ConsumeTradeColumns{
	ConsumeTradeId:           "consume_trade_id",
	TradeTitle:               "trade_title",
	OrderId:                  "order_id",
	BuyerId:                  "buyer_id",
	BuyerStoreId:             "buyer_store_id",
	StoreId:                  "store_id",
	SubsiteId:                "subsite_id",
	SellerId:                 "seller_id",
	ChainId:                  "chain_id",
	TradeIsPaid:              "trade_is_paid",
	TradeTypeId:              "trade_type_id",
	PaymentChannelId:         "payment_channel_id",
	TradeModeId:              "trade_mode_id",
	RechargeLevelId:          "recharge_level_id",
	CurrencyId:               "currency_id",
	CurrencySymbolLeft:       "currency_symbol_left",
	OrderPaymentAmount:       "order_payment_amount",
	OrderCommissionFee:       "order_commission_fee",
	TradePaymentAmount:       "trade_payment_amount",
	TradePaymentMoney:        "trade_payment_money",
	TradePaymentRechargeCard: "trade_payment_recharge_card",
	TradePaymentPoints:       "trade_payment_points",
	TradePaymentSp:           "trade_payment_sp",
	TradePaymentCredit:       "trade_payment_credit",
	TradePaymentRedpack:      "trade_payment_redpack",
	TradeDiscount:            "trade_discount",
	TradeAmount:              "trade_amount",
	TradeDesc:                "trade_desc",
	TradeRemark:              "trade_remark",
	TradeCreateTime:          "trade_create_time",
	TradePaidTime:            "trade_paid_time",
	TradeDelete:              "trade_delete",
	Version:                  "version",
	PaymentTime:              "payment_time",
	CreatedAt:                "created_at",
	UpdatedAt:                "updated_at",
	PrimaryKey:               "consume_trade_id",
}

// NewConsumeTradeDao creates and returns a new DAO object for table data access.
func NewConsumeTradeDao() *ConsumeTradeDao {
	return &ConsumeTradeDao{
		group:   "pay",
		table:   "pay_consume_trade",
		columns: consumeTradeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConsumeTradeDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConsumeTradeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConsumeTradeDao) Columns() ConsumeTradeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConsumeTradeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConsumeTradeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConsumeTradeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
