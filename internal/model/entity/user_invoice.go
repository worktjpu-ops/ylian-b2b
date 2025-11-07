package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserInvoice is the golang structure for table user_invoice.
type UserInvoice struct {
	UserInvoiceId         int         `json:"user_invoice_id"         ` // 发票编号
	UserId                uint        `json:"user_id"                 ` // 所属用户
	InvoiceTitle          string      `json:"invoice_title"           ` // 发票抬头
	InvoiceCompanyCode    string      `json:"invoice_company_code"    ` // 纳税人识别号
	InvoiceContent        string      `json:"invoice_content"         ` // 发票内容
	InvoiceIsCompany      bool        `json:"invoice_is_company"      ` // 公司开票(BOOL):0-个人;1-公司
	InvoiceIsElectronic   bool        `json:"invoice_is_electronic"   ` // 电子发票(ENUM):0-纸质发票;1-电子发票
	InvoiceType           uint        `json:"invoice_type"            ` // 发票类型(ENUM):1-普通发票;2-增值税专用发票
	InvoiceDatetime       *gtime.Time `json:"invoice_datetime"        ` // 添加时间
	InvoiceAddress        string      `json:"invoice_address"         ` // 单位地址
	InvoicePhone          string      `json:"invoice_phone"           ` // 单位电话
	InvoiceBankname       string      `json:"invoice_bankname"        ` // 开户银行
	InvoiceBankaccount    string      `json:"invoice_bankaccount"     ` // 银行账号
	InvoiceContactMobile  string      `json:"invoice_contact_mobile"  ` // 收票人手机
	InvoiceContactEmail   string      `json:"invoice_contact_email"   ` // 收票人邮箱
	InvoiceIsDefault      int         `json:"invoice_is_default"      ` // 是否默认
	InvoiceContactName    string      `json:"invoice_contact_name"    ` // 收票人
	InvoiceContactArea    string      `json:"invoice_contact_area"    ` // 收票人地区
	InvoiceContactAddress string      `json:"invoice_contact_address" ` // 收票详细地址
}
