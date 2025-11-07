package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderInfoDao is the data access object for table trade_order_info.
type OrderInfoDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns OrderInfoColumns // columns contains all the column names of Table for convenient usage.
}

// OrderInfoColumns defines and stores column names for table trade_order_info.
type OrderInfoColumns struct {
	OrderId                     string // 订单编号
	OrderTitle                  string // 订单标题
	BuyerId                     string // 买家编号
	BuyerStoreId                string // 卖家店铺编号
	StoreId                     string // 卖家店铺编号
	SubsiteId                   string // 所属分站:0-总站
	KindId                      string // 订单种类(ENUM): 1201-实物 ; 1202-教育类 ; 1203-电子卡券  ; 1204-其它
	OrderLockStatus             string // 锁定状态(BOOL):0-正常;1-锁定,退款退货
	OrderIsSettlemented         string // 订单是否结算(BOOL):0-未结算; 1-已结算
	OrderSettlementTime         string // 订单结算时间
	OrderBuyerEvaluationStatus  string // 买家针对订单对店铺评价(ENUM): 0-未评价;1-已评价;  2-已过期未评价
	OrderSellerEvaluationStatus string // 卖家评价状态(ENUM):0-未评价;1-已评价;  2-已过期未评价
	OrderBuyerHidden            string // 买家删除(BOOL): 1-是; 0-否
	OrderShopHidden             string // 店铺删除(BOOL): 1-是; 0-否
	PaymentTypeId               string // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	PaymentTime                 string // 付款时间
	OrderStateId                string // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	OrderIsReview               string // 订单审核(BOOL):0-未审核;1-已审核;
	OrderFinanceReview          string // 财务状态(BOOL):0-未审核;1-已审核
	OrderIsPaid                 string // 付款状态(ENUM):3010-未付款;3011-付款待审核;3012-部分付款;3013-已付款
	OrderIsOut                  string // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	OrderIsShipped              string // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	OrderIsReceived             string // 收货状态(ENUM):3040-未收货;3041-部分收货;3042-已收货
	OrderReceivedTime           string // 订单签收时间
	ChainId                     string // 门店编号
	DeliveryTypeId              string // 配送方式
	OrderIsOffline              string // 线下订单(BOOL):0-线上;1-线下
	OrderExpressPrint           string // 是否打印(BOOL):0-未打印;1-已打印
	OrderIsSync                 string // 是否ERP同步(BOOL):0-未同步; 1-已同步
	StoreIsSelfsupport          string // 是否自营(ENUM): 1-自营;0-非自营
	StoreType                   string // 店铺类型(ENUM): 1-卖家店铺; 2-供应商店铺
	StateProcess                string // 订单状态流程配置
	DistributorUserId           string // 分销商编号:用户编号
	OrderIsCb                   string // 跨境订单(BOOL):0-否; 1-是
	OrderIsCbSync               string // 是否报关(BOOL):0-否; 1-是
	SrcOrderId                  string // 来源订单
	OrderIsTransfer             string // 是否代发(BOOL):0-否; 1-是
	OrderIsTransferNote         string // 转单执行结果
	OrderFxIsSettlemented       string // 佣金是否发放(BOOL):0 -未发放;1 -已发放
	OrderFxSettlementTime       string // 佣金结算时间
	OrderType                   string // 订单类型(ENUM)
	OrderWithdrawConfirm        string // 提现审核(BOOL):0-未审核; 1-已审核
	PaymentFormId               string // 支付方式(BOOL):1-先预约后支付;0-先支付后预约
	CartTypeId                  string // 购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销
	CardKindId                  string // 商品绑定卡片类型(ENUM): 1001-次卡商品; 1002-优惠券商品;1003-券码商品;
	CreateTime                  string // 下单时间:检索使用
	UpdateTime                  string // 当前状态的处理时间
	CreatedAt                   string //
	UpdatedAt                   string //
	Version                     string // 乐观锁
	CreditRepayStatus           string // 还款状态（不需要还款-10; 需要还款-20;  已经还款-30;）
	CreditRepayTime             string // 还款时间
	BNoteNum                    string // 留言次数
	SNoteNum                    string // 备注次数
	SalespersonId               string //
	SuggestWarehouseId          string // 订单优先发货仓库，发货时可以选择其他仓库
	ExpectedDeliveryTime        string // 期望发货时间
	ReviewAt                    string // 订单审核时间
	FinanceReviewAt             string // 订单审核时间
}

// orderInfoColumns holds the columns for table trade_order_info.
var orderInfoColumns = OrderInfoColumns{
	OrderId:                     "order_id",
	OrderTitle:                  "order_title",
	BuyerId:                     "buyer_id",
	BuyerStoreId:                "buyer_store_id",
	StoreId:                     "store_id",
	SubsiteId:                   "subsite_id",
	KindId:                      "kind_id",
	OrderLockStatus:             "order_lock_status",
	OrderIsSettlemented:         "order_is_settlemented",
	OrderSettlementTime:         "order_settlement_time",
	OrderBuyerEvaluationStatus:  "order_buyer_evaluation_status",
	OrderSellerEvaluationStatus: "order_seller_evaluation_status",
	OrderBuyerHidden:            "order_buyer_hidden",
	OrderShopHidden:             "order_shop_hidden",
	PaymentTypeId:               "payment_type_id",
	PaymentTime:                 "payment_time",
	OrderStateId:                "order_state_id",
	OrderIsReview:               "order_is_review",
	OrderFinanceReview:          "order_finance_review",
	OrderIsPaid:                 "order_is_paid",
	OrderIsOut:                  "order_is_out",
	OrderIsShipped:              "order_is_shipped",
	OrderIsReceived:             "order_is_received",
	OrderReceivedTime:           "order_received_time",
	ChainId:                     "chain_id",
	DeliveryTypeId:              "delivery_type_id",
	OrderIsOffline:              "order_is_offline",
	OrderExpressPrint:           "order_express_print",
	OrderIsSync:                 "order_is_sync",
	StoreIsSelfsupport:          "store_is_selfsupport",
	StoreType:                   "store_type",
	StateProcess:                "state_process",
	DistributorUserId:           "distributor_user_id",
	OrderIsCb:                   "order_is_cb",
	OrderIsCbSync:               "order_is_cb_sync",
	SrcOrderId:                  "src_order_id",
	OrderIsTransfer:             "order_is_transfer",
	OrderIsTransferNote:         "order_is_transfer_note",
	OrderFxIsSettlemented:       "order_fx_is_settlemented",
	OrderFxSettlementTime:       "order_fx_settlement_time",
	OrderType:                   "order_type",
	OrderWithdrawConfirm:        "order_withdraw_confirm",
	PaymentFormId:               "payment_form_id",
	CartTypeId:                  "cart_type_id",
	CardKindId:                  "card_kind_id",
	CreateTime:                  "create_time",
	UpdateTime:                  "update_time",
	CreatedAt:                   "created_at",
	UpdatedAt:                   "updated_at",
	Version:                     "version",
	CreditRepayStatus:           "credit_repay_status",
	CreditRepayTime:             "credit_repay_time",
	BNoteNum:                    "b_note_num",
	SNoteNum:                    "s_note_num",
	SalespersonId:               "salesperson_id",
	SuggestWarehouseId:          "suggest_warehouse_id",
	ExpectedDeliveryTime:        "expected_delivery_time",
	ReviewAt:                    "review_at",
	FinanceReviewAt:             "finance_review_at",
}

// NewOrderInfoDao creates and returns a new DAO object for table data access.
func NewOrderInfoDao() *OrderInfoDao {
	return &OrderInfoDao{
		group:   "trade",
		table:   "trade_order_info",
		columns: orderInfoColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *OrderInfoDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *OrderInfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *OrderInfoDao) Columns() OrderInfoColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *OrderInfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *OrderInfoDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *OrderInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
