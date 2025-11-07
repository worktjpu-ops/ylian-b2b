// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// YeepayMerchantDao is the data access object for table pay_yeepay_merchant.
type YeepayMerchantDao struct {
	table   string                // table is the underlying table name of the DAO.
	group   string                // group is the database configuration group name of current DAO.
	columns YeepayMerchantColumns // columns contains all the column names of Table for convenient usage.
}

// YeepayMerchantColumns defines and stores column names for table pay_yeepay_merchant.
type YeepayMerchantColumns struct {
	MerId               string // 自增 id
	StoreId             string // 店铺 id
	UserId              string // 操作用户 id
	MerchantNo          string // 入网生成的易宝内部商户编号
	ApplicationNo       string // 入网申请单编号
	RequestNo           string // 入网请求号
	ApplicationInfo     string // 申请原始信息
	ApplicationStatus   string // 申请状态 REVIEWING:申请审核中 REVIEW_BACK:申请已驳回 AGREEMENT_SIGNING:协议待签署 BUSINESS_OPENING:业务开通中 COMPLETED:申请已完成
	AgreementSignUrl    string // 当申请状态为“协议待签署”时，回调给商户该协议签署地址
	ProgressDescription string // 当申请状态为“真实性验证中”时，回调给商户入网进度说明。\"REMIT_AUTH\"(待打款验资)
	AuditOpinion        string // “申请已驳回”或者“申请已完成”时，回传的审核意见
	MerchantStatus      string // 商户状态 ACTIVE：活跃中 FROZEN：已冻结 OPERATION_EXCEPTION：运营异常
	ReasonList          string // 运营异常原因 SILENT_MERCHANT：沉默商户 INSPECTION_EXCEPTION：巡检异常 SUPPLEMENTARY_MATERIAL_TIMEOUT：后补材料超时 AGGREEMENT_NOT_RECEIVE：协议未回 OTHER：其他
	NotifyText          string // 易宝回调信息
	CreatedAt           string //
	UpdatedAt           string //
}

// yeepayMerchantColumns holds the columns for table pay_yeepay_merchant.
var yeepayMerchantColumns = YeepayMerchantColumns{
	MerId:               "mer_id",
	StoreId:             "store_id",
	UserId:              "user_id",
	MerchantNo:          "merchant_no",
	ApplicationNo:       "application_no",
	RequestNo:           "request_no",
	ApplicationInfo:     "application_info",
	ApplicationStatus:   "application_status",
	AgreementSignUrl:    "agreement_sign_url",
	ProgressDescription: "progress_description",
	AuditOpinion:        "audit_opinion",
	MerchantStatus:      "merchant_status",
	ReasonList:          "reason_list",
	NotifyText:          "notify_text",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
}

// NewYeepayMerchantDao creates and returns a new DAO object for table data access.
func NewYeepayMerchantDao() *YeepayMerchantDao {
	return &YeepayMerchantDao{
		group:   "pay",
		table:   "pay_yeepay_merchant",
		columns: yeepayMerchantColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *YeepayMerchantDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *YeepayMerchantDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *YeepayMerchantDao) Columns() YeepayMerchantColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *YeepayMerchantDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *YeepayMerchantDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *YeepayMerchantDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
