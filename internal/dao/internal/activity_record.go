// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ActivityRecordDao is the data access object for table marketing_activity_record.
type ActivityRecordDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns ActivityRecordColumns // columns contains all the column names of Table for convenient usage.
}

// ActivityRecordColumns defines and stores column names for table marketing_activity_record.
type ActivityRecordColumns struct {
	ActRecordId     string // 领卡记录编号
	ActId           string // 权益卡编号
	ActName         string // 权益卡名称
	StoreId         string // 发放人店铺编号
	UserId          string // 发放人
	BuyerStoreId    string // 申请人店铺编号
	BuyerId         string // 申请人
	State           string // 活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭
	ActValidityType string // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	ActEndAt        string // 活动结束时间，用于检索
	CreatedAt       string //
	UpdatedAt       string //
}

// activityRecordColumns holds the columns for table marketing_activity_record.
var activityRecordColumns = ActivityRecordColumns{
	ActRecordId:     "act_record_id",
	ActId:           "act_id",
	ActName:         "act_name",
	StoreId:         "store_id",
	UserId:          "user_id",
	BuyerStoreId:    "buyer_store_id",
	BuyerId:         "buyer_id",
	State:           "state",
	ActValidityType: "act_validity_type",
	ActEndAt:        "act_end_at",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewActivityRecordDao creates and returns a new DAO object for table data access.
func NewActivityRecordDao() *ActivityRecordDao {
	return &ActivityRecordDao{
		group:   "marketing",
		table:   "marketing_activity_record",
		columns: activityRecordColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ActivityRecordDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ActivityRecordDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ActivityRecordDao) Columns() ActivityRecordColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ActivityRecordDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ActivityRecordDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ActivityRecordDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
