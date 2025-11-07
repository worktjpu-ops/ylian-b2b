// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ActivityBaseDao is the data access object for table marketing_activity_base.
type ActivityBaseDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns ActivityBaseColumns // columns contains all the column names of Table for convenient usage.
}

// ActivityBaseColumns defines and stores column names for table marketing_activity_base.
type ActivityBaseColumns struct {
	ActId              string // 权益卡编号
	StoreId            string // 发放人店铺编号
	UserId             string // 发放人
	ActName            string // 活动名称
	ActState           string // 活动状态(ENUM):1-正常;2-已结束;3-管理员关闭;4-商家关闭
	ActTypeId          string // 权益类型: 1001 会员价；1002 打折；1003 包邮
	ActRule            string // 活动规则(JSON):不检索
	ActValidityType    string // 卡有效期类型: Forever 永久有效；WithInDate 限期天内有效；WithInPeriod 限期时间段内有效；
	ActValidityRule    string // 卡有效期规则
	ActStartAt         string // 活动开始时间，用于检索
	ActEndAt           string // 活动结束时间，用于检索
	ActReceiveType     string // 领取类型：GetIt 直接领取；Pay 付费领取；Condition 满足条件领取
	ActReceiveRule     string // 领取规则：{}
	ActReceiveLimit    string // 领取限制，用于检索：-1 不限次数，>0 限制次数
	ActOverdueDisposal string // 过期处置：NoEnjoy 无法享受该权益卡；
	ActBackColor       string // 活动背景色
	ActBackImage       string // 活动背图片
	ActRemark          string // 活动须知
	ActSetting         string // 激活设置
	ActProtocolConfirm string // 协议确认
	CustomSrvPhone     string // 客服电话
	CreatedAt          string //
	UpdatedAt          string //
}

// activityBaseColumns holds the columns for table marketing_activity_base.
var activityBaseColumns = ActivityBaseColumns{
	ActId:              "act_id",
	StoreId:            "store_id",
	UserId:             "user_id",
	ActName:            "act_name",
	ActState:           "act_state",
	ActTypeId:          "act_type_id",
	ActRule:            "act_rule",
	ActValidityType:    "act_validity_type",
	ActValidityRule:    "act_validity_rule",
	ActStartAt:         "act_start_at",
	ActEndAt:           "act_end_at",
	ActReceiveType:     "act_receive_type",
	ActReceiveRule:     "act_receive_rule",
	ActReceiveLimit:    "act_receive_limit",
	ActOverdueDisposal: "act_overdue_disposal",
	ActBackColor:       "act_back_color",
	ActBackImage:       "act_back_image",
	ActRemark:          "act_remark",
	ActSetting:         "act_setting",
	ActProtocolConfirm: "act_protocol_confirm",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewActivityBaseDao creates and returns a new DAO object for table data access.
func NewActivityBaseDao() *ActivityBaseDao {
	return &ActivityBaseDao{
		group:   "marketing",
		table:   "marketing_activity_base",
		columns: activityBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ActivityBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ActivityBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ActivityBaseDao) Columns() ActivityBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ActivityBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ActivityBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ActivityBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
