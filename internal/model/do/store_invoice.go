// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreInvoice is the golang structure of table shop_store_invoice for DAO operations like Where/Data.
type StoreInvoice struct {
	g.Meta                `orm:"table:shop_store_invoice, do:true"`
	InvoiceId             interface{} // 发票编号
	UserId                interface{} // 创建者
	StoreId               interface{} // 所属店铺
	InvoiceTitle          interface{} // 发票抬头
	InvoiceCompanyCode    interface{} // 纳税人识别号
	InvoiceContent        interface{} // 发票内容
	InvoiceIsCompany      interface{} // 公司开票(BOOL):0-个人;1-公司
	InvoiceIsElectronic   interface{} // 电子发票(ENUM):0-纸质发票;1-电子发票
	InvoiceType           interface{} // 发票类型(ENUM):1-普通发票;2-增值税专用发票
	InvoiceAddress        interface{} // 单位地址
	InvoicePhone          interface{} // 单位电话
	InvoiceBankname       interface{} // 开户银行
	InvoiceBankaccount    interface{} // 银行账号
	InvoiceContactMobile  interface{} // 收票人手机
	InvoiceContactEmail   interface{} // 收票人邮箱
	InvoiceIsDefault      interface{} // 是否默认
	InvoiceContactName    interface{} // 收票人
	InvoiceContactArea    interface{} // 收票人地区
	InvoiceContactAddress interface{} // 收票详细地址
	CreatedAt             *gtime.Time // 添加时间
	UpdatedAt             *gtime.Time // 添加时间
}
