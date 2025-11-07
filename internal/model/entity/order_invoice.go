package entity

// OrderInvoice is the golang structure for table order_invoice.
type OrderInvoice struct {
	OrderInvoiceId        int     `json:"order_invoice_id"        ` // 发票编号
	OrderId               string  `json:"order_id"                ` // 订单编号
	UserId                uint    `json:"user_id"                 ` // 所属用户
	StoreId               int     `json:"store_id"                ` // 店铺编号
	InvoiceTitle          string  `json:"invoice_title"           ` // 发票抬头
	InvoiceContent        string  `json:"invoice_content"         ` // 发票内容
	InvoiceAmount         float64 `json:"invoice_amount"          ` // 开票金额
	InvoiceCompanyCode    string  `json:"invoice_company_code"    ` // 纳税人识别号
	InvoiceIsCompany      bool    `json:"invoice_is_company"      ` // 公司开票(BOOL):0-个人;1-公司
	InvoiceIsElectronic   bool    `json:"invoice_is_electronic"   ` // 电子发票(ENUM):0-纸质发票;1-电子发票
	InvoiceType           int     `json:"invoice_type"            ` // 发票类型(ENUM):1-普通发票;2-增值税专用发票
	InvoiceStatus         bool    `json:"invoice_status"          ` // 开票状态(BOOL): 0-未开票; 1-已开票;
	InvoiceImg            string  `json:"invoice_img"             ` // 电子发票图片
	InvoiceDatetime       uint64  `json:"invoice_datetime"        ` // 开票时间
	InvoiceAddress        string  `json:"invoice_address"         ` // 单位地址
	InvoicePhone          string  `json:"invoice_phone"           ` // 单位电话
	InvoiceBankname       string  `json:"invoice_bankname"        ` // 开户银行
	InvoiceBankaccount    string  `json:"invoice_bankaccount"     ` // 银行账号
	InvoiceContactName    string  `json:"invoice_contact_name"    ` // 收票人
	InvoiceContactArea    string  `json:"invoice_contact_area"    ` // 收票人地区
	InvoiceContactAddress string  `json:"invoice_contact_address" ` // 收票详细地址
	UserIntl              string  `json:"user_intl"               ` // 国家编码
	UserMobile            string  `json:"user_mobile"             ` // 手机号码(mobile)
	UserEmail             string  `json:"user_email"              ` // 用户邮箱(email)
	OrderIsPaid           bool    `json:"order_is_paid"           ` // 是否支付(BOOL): 0-未支付; 1-已支付;
	InvoiceTime           uint64  `json:"invoice_time"            ` // 创建时间
	InvoiceCancel         bool    `json:"invoice_cancel"          ` // 是否取消(BOOL): 0-未取消; 1-取消;
}
