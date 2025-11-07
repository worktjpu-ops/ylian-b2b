// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnRefundDao is the data access object for table trade_order_return_refund.
type OrderReturnRefundDao struct {
	table   string                   // table is the underlying table name of the DAO.
	group   string                   // group is the database configuration group name of current DAO.
	columns OrderReturnRefundColumns // columns contains all the column names of Table for convenient usage.
}

// OrderReturnRefundColumns defines and stores column names for table trade_order_return_refund.
type OrderReturnRefundColumns struct {
	RefundId            string // 编号
	OrderId             string // 订单编号
	ReturnId            string // 退单号
	StoreId             string // 店铺编号
	BuyerStoreId        string // 买家是否有店铺
	ReturnRefundAmount  string //
	CtcId               string //
	Code                string //
	Message             string //
	ParentMerchantNo    string // 发起方商编
	MerchantNo          string // 商户编号
	RefundRequestId     string // 商户退款请求号
	UniqueRefundNo      string // 易宝退款订单号 商户退款请求对应在易宝的退款单号
	Status              string // 退款订单状态 PROCESSING：退款处理中 SUCCESS：退款成功 FAILED：退款失败 CANCEL:退款关闭,商户通知易宝结束该笔退款后返回该状态 SUSPEND:退款中断,如需继续退款,请调用上送卡信息退款进行打款退款;如想结束退款,请调用结束退款来关闭退款订单 说明:调用申请极速退款、上送卡信息退款、结束退款前,请联系易宝提前开通相应的退款服务。
	RefundAmount        string // 退款申请金额
	RefundRequestDate   string // 退款受理时间
	RefundMerchantFee   string // 退还商户手续费，在退款成功时返回
	RefundAccountDetail string // 退款资金来源信息 debitAmount：扣账金额 accountType：扣账资金来源 扣账资金来源枚举值： FUND_ACCOUNT：资金账户余额 DIVIDE_ACCOUNT：分账账户余额 SETTLE_ACCOUNT：待结算账户余额 示例值：[{"accountType":"FUND_ACCOUNT","debitAmount":6.00}]
	RefundCsFinishDate  string // 扣账时间 格式：yyyy-MM-dd HH:mm:ss
	Notify              string //
	CtrId               string //
	CreatedAt           string //
	UpdatedAt           string //
}

// orderReturnRefundColumns holds the columns for table trade_order_return_refund.
var orderReturnRefundColumns = OrderReturnRefundColumns{
	RefundId:            "refund_id",
	OrderId:             "order_id",
	ReturnId:            "return_id",
	StoreId:             "store_id",
	BuyerStoreId:        "buyer_store_id",
	ReturnRefundAmount:  "return_refund_amount",
	CtcId:               "ctc_id",
	Code:                "code",
	Message:             "message",
	ParentMerchantNo:    "parent_merchant_no",
	MerchantNo:          "merchant_no",
	RefundRequestId:     "refund_request_id",
	UniqueRefundNo:      "unique_refund_no",
	Status:              "status",
	RefundAmount:        "refund_amount",
	RefundRequestDate:   "refund_request_date",
	RefundMerchantFee:   "refund_merchant_fee",
	RefundAccountDetail: "refund_account_detail",
	RefundCsFinishDate:  "refund_cs_finish_date",
	Notify:              "notify",
	CtrId:               "ctr_id",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
}

// NewOrderReturnRefundDao creates and returns a new DAO object for table data access.
func NewOrderReturnRefundDao() *OrderReturnRefundDao {
	return &OrderReturnRefundDao{
		group:   "trade",
		table:   "trade_order_return_refund",
		columns: orderReturnRefundColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderReturnRefundDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderReturnRefundDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderReturnRefundDao) Columns() OrderReturnRefundColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderReturnRefundDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderReturnRefundDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderReturnRefundDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
