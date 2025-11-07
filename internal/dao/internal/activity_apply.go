// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ActivityApplyDao is the data access object for table marketing_activity_apply.
type ActivityApplyDao struct {
	table   string               // table is the underlying table name of the DAO.
	group   string               // group is the database configuration group name of current DAO.
	columns ActivityApplyColumns // columns contains all the column names of Table for convenient usage.
}

// ActivityApplyColumns defines and stores column names for table marketing_activity_apply.
type ActivityApplyColumns struct {
	ActApplyId   string // 申请记录编号
	ActId        string // 权益卡编号
	ActName      string // 权益卡名称
	BuyerStoreId string // 申请人店铺编号
	BuyerId      string // 申请人
	StoreId      string // 发放人店铺编号
	Phone        string // 手机号
	Sex          string // 性别
	Birthday     string // 生日
	Address      string // 地址
	Wxchat       string // 微信号
	ApplyState   string // 申请状态(ENUM):1-申请中;2-已同意;3-已驳回;
	CreatedAt    string //
	UpdatedAt    string //
}

// activityApplyColumns holds the columns for table marketing_activity_apply.
var activityApplyColumns = ActivityApplyColumns{
	ActApplyId:   "act_apply_id",
	ActId:        "act_id",
	ActName:      "act_name",
	BuyerStoreId: "buyer_store_id",
	BuyerId:      "buyer_id",
	StoreId:      "store_id",
	Phone:        "phone",
	Sex:          "sex",
	Birthday:     "birthday",
	Address:      "address",
	Wxchat:       "wxchat",
	ApplyState:   "apply_state",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewActivityApplyDao creates and returns a new DAO object for table data access.
func NewActivityApplyDao() *ActivityApplyDao {
	return &ActivityApplyDao{
		group:   "marketing",
		table:   "marketing_activity_apply",
		columns: activityApplyColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ActivityApplyDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ActivityApplyDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ActivityApplyDao) Columns() ActivityApplyColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ActivityApplyDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ActivityApplyDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ActivityApplyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
