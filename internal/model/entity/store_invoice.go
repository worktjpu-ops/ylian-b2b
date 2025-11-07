// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreInvoice is the golang structure for table store_invoice.
type StoreInvoice struct {
	InvoiceId             int64       `json:"invoiceId"             orm:"invoice_id"              ` // 发票编号
	UserId                int64       `json:"userId"                orm:"user_id"                 ` // 创建者
	StoreId               int64       `json:"storeId"               orm:"store_id"                ` // 所属店铺
	InvoiceTitle          string      `json:"invoiceTitle"          orm:"invoice_title"           ` // 发票抬头
	InvoiceCompanyCode    string      `json:"invoiceCompanyCode"    orm:"invoice_company_code"    ` // 纳税人识别号
	InvoiceContent        string      `json:"invoiceContent"        orm:"invoice_content"         ` // 发票内容
	InvoiceIsCompany      bool        `json:"invoiceIsCompany"      orm:"invoice_is_company"      ` // 公司开票(BOOL):0-个人;1-公司
	InvoiceIsElectronic   bool        `json:"invoiceIsElectronic"   orm:"invoice_is_electronic"   ` // 电子发票(ENUM):0-纸质发票;1-电子发票
	InvoiceType           int         `json:"invoiceType"           orm:"invoice_type"            ` // 发票类型(ENUM):1-普通发票;2-增值税专用发票
	InvoiceAddress        string      `json:"invoiceAddress"        orm:"invoice_address"         ` // 单位地址
	InvoicePhone          string      `json:"invoicePhone"          orm:"invoice_phone"           ` // 单位电话
	InvoiceBankname       string      `json:"invoiceBankname"       orm:"invoice_bankname"        ` // 开户银行
	InvoiceBankaccount    string      `json:"invoiceBankaccount"    orm:"invoice_bankaccount"     ` // 银行账号
	InvoiceContactMobile  string      `json:"invoiceContactMobile"  orm:"invoice_contact_mobile"  ` // 收票人手机
	InvoiceContactEmail   string      `json:"invoiceContactEmail"   orm:"invoice_contact_email"   ` // 收票人邮箱
	InvoiceIsDefault      int         `json:"invoiceIsDefault"      orm:"invoice_is_default"      ` // 是否默认
	InvoiceContactName    string      `json:"invoiceContactName"    orm:"invoice_contact_name"    ` // 收票人
	InvoiceContactArea    string      `json:"invoiceContactArea"    orm:"invoice_contact_area"    ` // 收票人地区
	InvoiceContactAddress string      `json:"invoiceContactAddress" orm:"invoice_contact_address" ` // 收票详细地址
	CreatedAt             *gtime.Time `json:"createdAt"             orm:"created_at"              ` // 添加时间
	UpdatedAt             *gtime.Time `json:"updatedAt"             orm:"updated_at"              ` // 添加时间
}
