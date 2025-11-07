// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreInvoiceDao is the data access object for table shop_store_invoice.
type StoreInvoiceDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns StoreInvoiceColumns // columns contains all the column names of Table for convenient usage.
}

// StoreInvoiceColumns defines and stores column names for table shop_store_invoice.
type StoreInvoiceColumns struct {
	InvoiceId             string // 发票编号
	UserId                string // 创建者
	StoreId               string // 所属店铺
	InvoiceTitle          string // 发票抬头
	InvoiceCompanyCode    string // 纳税人识别号
	InvoiceContent        string // 发票内容
	InvoiceIsCompany      string // 公司开票(BOOL):0-个人;1-公司
	InvoiceIsElectronic   string // 电子发票(ENUM):0-纸质发票;1-电子发票
	InvoiceType           string // 发票类型(ENUM):1-普通发票;2-增值税专用发票
	CreatedAt             string // 添加时间
	InvoiceAddress        string // 单位地址
	InvoicePhone          string // 单位电话
	InvoiceBankname       string // 开户银行
	InvoiceBankaccount    string // 银行账号
	InvoiceContactMobile  string // 收票人手机
	InvoiceContactEmail   string // 收票人邮箱
	InvoiceIsDefault      string // 是否默认
	InvoiceContactName    string // 收票人
	InvoiceContactArea    string // 收票人地区
	InvoiceContactAddress string // 收票详细地址
	UpdatedAt             string // 添加时间
}

// storeInvoiceColumns holds the columns for table shop_store_invoice.
var storeInvoiceColumns = StoreInvoiceColumns{
	InvoiceId:             "invoice_id",
	UserId:                "user_id",
	StoreId:               "store_id",
	InvoiceTitle:          "invoice_title",
	InvoiceCompanyCode:    "invoice_company_code",
	InvoiceContent:        "invoice_content",
	InvoiceIsCompany:      "invoice_is_company",
	InvoiceIsElectronic:   "invoice_is_electronic",
	InvoiceType:           "invoice_type",
	InvoiceAddress:        "invoice_address",
	InvoicePhone:          "invoice_phone",
	InvoiceBankname:       "invoice_bankname",
	InvoiceBankaccount:    "invoice_bankaccount",
	InvoiceContactMobile:  "invoice_contact_mobile",
	InvoiceContactEmail:   "invoice_contact_email",
	InvoiceIsDefault:      "invoice_is_default",
	InvoiceContactName:    "invoice_contact_name",
	InvoiceContactArea:    "invoice_contact_area",
	InvoiceContactAddress: "invoice_contact_address",
	CreatedAt:             "created_at",
	UpdatedAt:             "updated_at",
}

// NewStoreInvoiceDao creates and returns a new DAO object for table data access.
func NewStoreInvoiceDao() *StoreInvoiceDao {
	return &StoreInvoiceDao{
		group:   "shop",
		table:   "shop_store_invoice",
		columns: storeInvoiceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreInvoiceDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreInvoiceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreInvoiceDao) Columns() StoreInvoiceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreInvoiceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreInvoiceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreInvoiceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
