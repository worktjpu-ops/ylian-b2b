package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnDao is the data access object for table trade_order_return.
type OrderReturnDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns OrderReturnColumns // columns contains all the column names of Table for convenient usage.
}

// OrderReturnColumns defines and stores column names for table trade_order_return.
type OrderReturnColumns struct {
	ReturnId                   string // 退单号
	ServiceTypeId              string // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	OrderId                    string // 订单编号
	ReturnRefundAmount         string // 退款金额
	ReturnRefundPoint          string // 积分部分
	StoreId                    string // 店铺编号
	BuyerUserId                string // 买家编号
	BuyerStoreId               string // 买家是否有店铺
	ReturnAddTime              string // 添加时间
	ReturnReasonId             string // 退款理由编号
	ReturnBuyerMessage         string // 买家退货备注
	ReturnAddrContacter        string // 收货人
	ReturnTel                  string // 联系电话
	ReturnAddr                 string // 收货地址详情
	ReturnPostCode             string // 邮编
	ExpressId                  string // 物流公司编号
	ReturnTrackingName         string // 物流名称
	ReturnTrackingNumber       string // 出货单号
	PlantformReturnStateId     string // 申请状态平台(ENUM):3180-未申请;3181-待处理;3182-为已完成
	ReturnStateId              string // 卖家处理状态(ENUM): 3100-【客户】提交退单;3110-审核通过;3211-颖链自动审核通过;3120-审核不通过;3130-【客户】买家取消
	ReturnIsPaid               string // 退款完成
	ReturnIsShippingFee        string // 退货类型(BOOL): 0-退款单;1-退运费单
	ReturnShippingFee          string // 退运费额度
	ReturnFlag                 string // 退货类型(ENUM): 0-不用退货;1-需要退货
	ReturnType                 string // 申请类型(ENUM): 1-退款申请; 2-退货申请; 3-虚拟退款
	ReturnOrderLock            string // 订单锁定类型(BOOL):1-不用锁定;2-需要锁定
	ReturnItemStateId          string // 物流状态(LIST):2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	ReturnStoreTime            string // 商家处理时间
	ReturnStoreMessage         string // 商家备注
	ReturnCommisionFee         string // 退还佣金
	ReturnFinishTime           string // 退款完成时间
	ReturnPlatformMessage      string // 平台留言
	ReturnIsSettlemented       string // 订单是否结算(BOOL): 0-未结算; 1-已结算
	ReturnSettlementTime       string // 订单结算时间
	ReturnChannelCode          string // 退款渠道(ENUM):money-余额;alipay-支付宝;wx_native-微信
	ReturnChannelFlag          string // 渠道是否退款(ENUM): 0-待退; 1-已退; 2-异常
	ReturnChannelTime          string // 渠道退款时间
	ReturnChannelTransId       string // 渠道退款单号
	DepositTradeNo             string // 交易号
	PaymentChannelId           string // 支付渠道
	TradePaymentAmount         string // 实付金额:在线支付金额
	ReturnContactName          string // 联系人
	ReturnStoreUserId          string // 审核人员id
	ReturnWithdrawConfirm      string // 提现审核(BOOL):0-未审核; 1-已审核
	ReturnFinancialConfirm     string // 退款财务确认(BOOL):0-未确认; 1-已确认
	ReturnFinancialConfirmTime string // 退款财务确认时间
	SubsiteId                  string // 所属分站:0-总站
	CreatedAt                  string // 创建时间
	UpdatedAt                  string // 更新时间
}

// orderReturnColumns holds the columns for table trade_order_return.
var orderReturnColumns = OrderReturnColumns{
	ReturnId:                   "return_id",
	ServiceTypeId:              "service_type_id",
	OrderId:                    "order_id",
	ReturnRefundAmount:         "return_refund_amount",
	ReturnRefundPoint:          "return_refund_point",
	StoreId:                    "store_id",
	BuyerUserId:                "buyer_user_id",
	BuyerStoreId:               "buyer_store_id",
	ReturnAddTime:              "return_add_time",
	ReturnReasonId:             "return_reason_id",
	ReturnBuyerMessage:         "return_buyer_message",
	ReturnAddrContacter:        "return_addr_contacter",
	ReturnTel:                  "return_tel",
	ReturnAddr:                 "return_addr",
	ReturnPostCode:             "return_post_code",
	ExpressId:                  "express_id",
	ReturnTrackingName:         "return_tracking_name",
	ReturnTrackingNumber:       "return_tracking_number",
	PlantformReturnStateId:     "plantform_return_state_id",
	ReturnStateId:              "return_state_id",
	ReturnIsPaid:               "return_is_paid",
	ReturnIsShippingFee:        "return_is_shipping_fee",
	ReturnShippingFee:          "return_shipping_fee",
	ReturnFlag:                 "return_flag",
	ReturnType:                 "return_type",
	ReturnOrderLock:            "return_order_lock",
	ReturnItemStateId:          "return_item_state_id",
	ReturnStoreTime:            "return_store_time",
	ReturnStoreMessage:         "return_store_message",
	ReturnCommisionFee:         "return_commision_fee",
	ReturnFinishTime:           "return_finish_time",
	ReturnPlatformMessage:      "return_platform_message",
	ReturnIsSettlemented:       "return_is_settlemented",
	ReturnSettlementTime:       "return_settlement_time",
	ReturnChannelCode:          "return_channel_code",
	ReturnChannelFlag:          "return_channel_flag",
	ReturnChannelTime:          "return_channel_time",
	ReturnChannelTransId:       "return_channel_trans_id",
	DepositTradeNo:             "deposit_trade_no",
	PaymentChannelId:           "payment_channel_id",
	TradePaymentAmount:         "trade_payment_amount",
	ReturnContactName:          "return_contact_name",
	ReturnStoreUserId:          "return_store_user_id",
	ReturnWithdrawConfirm:      "return_withdraw_confirm",
	ReturnFinancialConfirm:     "return_financial_confirm",
	ReturnFinancialConfirmTime: "return_financial_confirm_time",
	SubsiteId:                  "subsite_id",
	CreatedAt:                  "created_at",
	UpdatedAt:                  "updated_at",
}

// NewOrderReturnDao creates and returns a new DAO object for table data access.
func NewOrderReturnDao() *OrderReturnDao {
	return &OrderReturnDao{
		group:   "trade",
		table:   "trade_order_return",
		columns: orderReturnColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderReturnDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderReturnDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderReturnDao) Columns() OrderReturnColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderReturnDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderReturnDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderReturnDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
