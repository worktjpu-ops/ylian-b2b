package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ConsumeRecordDao is the data access object for table pay_consume_record.
type ConsumeRecordDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns ConsumeRecordColumns // columns contains all the column names of Table for convenient usage.
}

// ConsumeRecordColumns defines and stores column names for table pay_consume_record.
type ConsumeRecordColumns struct {
	ConsumeRecordId                 string // 支付流水号
	OrderId                         string // 商户订单编号
	UserId                          string // 所属用编号
	UserNickname                    string // 昵称
	CurrencyId                      string // 货币编号
	CurrencySymbolLeft              string // 左符号
	RecordTotal                     string // 金额
	RecordMoney                     string // 金额:record_total-佣金
	RecordCommissionFee             string // 佣金:平台佣金针对销售收款
	RecordDistributionCommissionFee string // 分销佣金:针对销售收款
	RecordDate                      string // 年-月-日
	RecordYear                      string // 年
	RecordMonth                     string // 月
	RecordDay                       string // 日
	RecordTitle                     string // 标题
	RecordDesc                      string // 描述
	RecordTime                      string // 支付时间
	TradeTypeId                     string // 交易类型(ENUM):1201-购物; 1202-转账; 1203-充值; 1204-提现; 1205-销售; 1206-佣金; 1207-退货付款;1208-退货收款;1209-转账收款
	PaymentTypeId                   string // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	PaymentChannelId                string // 支付渠道
	StoreId                         string // 所属店铺
	ChainId                         string // 所属门店
	PaymentMetId                    string // 消费类型(ENUM):1-余额支付; 2-充值卡支付; 3-积分支付; 4-信用支付; 5-红包支付
	RecordEnable                    string // 状态(BOOL):1-已收款;0-作废
	SubsiteId                       string // 所属分站:0-总站
	Version                         string // 版本
	FundAccountId                   string // 账户 id
	BeforeBalance                   string // 更新前可用余额
	AfterBalance                    string // 更新后可用余额
	BeforeFrozenBalance             string // 更新前冻结余额
	AfterFrozenBalance              string // 更新后冻结余额
	PrimaryKey                      string // 主键
}

// consumeRecordColumns holds the columns for table pay_consume_record.
var consumeRecordColumns = ConsumeRecordColumns{
	ConsumeRecordId:                 "consume_record_id",
	OrderId:                         "order_id",
	UserId:                          "user_id",
	UserNickname:                    "user_nickname",
	CurrencyId:                      "currency_id",
	CurrencySymbolLeft:              "currency_symbol_left",
	RecordTotal:                     "record_total",
	RecordMoney:                     "record_money",
	RecordCommissionFee:             "record_commission_fee",
	RecordDistributionCommissionFee: "record_distribution_commission_fee",
	RecordDate:                      "record_date",
	RecordYear:                      "record_year",
	RecordMonth:                     "record_month",
	RecordDay:                       "record_day",
	RecordTitle:                     "record_title",
	RecordDesc:                      "record_desc",
	RecordTime:                      "record_time",
	TradeTypeId:                     "trade_type_id",
	PaymentTypeId:                   "payment_type_id",
	PaymentChannelId:                "payment_channel_id",
	StoreId:                         "store_id",
	ChainId:                         "chain_id",
	PaymentMetId:                    "payment_met_id",
	RecordEnable:                    "record_enable",
	SubsiteId:                       "subsite_id",
	Version:                         "version",
	FundAccountId:                   "fund_account_id",
	BeforeBalance:                   "before_balance",
	AfterBalance:                    "after_balance",
	BeforeFrozenBalance:             "before_frozen_balance",
	AfterFrozenBalance:              "after_frozen_balance",
	PrimaryKey:                      "consume_record_id",
}

// NewConsumeRecordDao creates and returns a new DAO object for table data access.
func NewConsumeRecordDao() *ConsumeRecordDao {
	return &ConsumeRecordDao{
		group:   "pay",
		table:   "pay_consume_record",
		columns: consumeRecordColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ConsumeRecordDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ConsumeRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ConsumeRecordDao) Columns() ConsumeRecordColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ConsumeRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ConsumeRecordDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ConsumeRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
