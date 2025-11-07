// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// WalletOrderDao is the data access object for table trade_wallet_order.
type WalletOrderDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns WalletOrderColumns // columns contains all the column names of Table for convenient usage.
}

// WalletOrderColumns defines and stores column names for table trade_wallet_order.
type WalletOrderColumns struct {
	Pid             string // 自增 id
	StoreId         string // 店铺编号
	UserId          string // 用户编号
	TradeTypeId     string // 1203-充值; 1204-提现;
	OrderId         string //
	RechargeLevelId string // 充值编号
	RechargeIsPaid  string // 付款状态(ENUM):3010-未付款;3013-已付款
	RechargePayTime string // 支付完成时间
	Amount          string // 交易金额
	Title           string // 标题
	WithdrawState   string // 提现状态(ENUM):10-申请中;20-提现通过;30-驳回;40-打款完成
	WithdrawPayTime string // 提现完成时间
	CreatedAt       string // 创建时间
	UpdatedAt       string // 更新时间
}

// walletOrderColumns holds the columns for table trade_wallet_order.
var walletOrderColumns = WalletOrderColumns{
	Pid:             "pid",
	StoreId:         "store_id",
	UserId:          "user_id",
	TradeTypeId:     "trade_type_id",
	OrderId:         "order_id",
	RechargeLevelId: "recharge_level_id",
	RechargeIsPaid:  "recharge_is_paid",
	RechargePayTime: "recharge_pay_time",
	Amount:          "amount",
	Title:           "title",
	WithdrawState:   "withdraw_state",
	WithdrawPayTime: "withdraw_pay_time",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewWalletOrderDao creates and returns a new DAO object for table data access.
func NewWalletOrderDao() *WalletOrderDao {
	return &WalletOrderDao{
		group:   "trade",
		table:   "trade_wallet_order",
		columns: walletOrderColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *WalletOrderDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *WalletOrderDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *WalletOrderDao) Columns() WalletOrderColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *WalletOrderDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *WalletOrderDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *WalletOrderDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// List 分页读取
func (dao *WalletOrderDao) List(ctx context.Context, in *model.WalletOrderListInput) (out *model.WalletOrderListOutput, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = &model.WalletOrderListOutput{
		Items: make([]*entity.WalletOrder, 0),
	}
	out.Page = in.Page
	out.Size = in.Size

	// 查询记录总数
	count, err1 := query.Count()
	if err1 != nil {
		return out, err1
	}

	out.Records = count
	out.Total = int(math.Ceil(float64(count) / float64(out.Size)))

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out.Items); err != nil {
		return out, err
	}

	return out, nil
}
