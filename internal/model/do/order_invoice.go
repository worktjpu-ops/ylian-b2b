package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderInvoice is the golang structure of table trade_order_invoice for DAO operations like Where/Data.
type OrderInvoice struct {
	g.Meta                `orm:"table:trade_order_invoice, do:true"`
	OrderInvoiceId        interface{} // 发票编号
	OrderId               interface{} // 订单编号
	UserId                interface{} // 所属用户
	StoreId               interface{} // 店铺编号
	InvoiceTitle          interface{} // 发票抬头
	InvoiceContent        interface{} // 发票内容
	InvoiceAmount         interface{} // 开票金额
	InvoiceCompanyCode    interface{} // 纳税人识别号
	InvoiceIsCompany      interface{} // 公司开票(BOOL):0-个人;1-公司
	InvoiceIsElectronic   interface{} // 电子发票(ENUM):0-纸质发票;1-电子发票
	InvoiceType           interface{} // 发票类型(ENUM):1-普通发票;2-增值税专用发票
	InvoiceStatus         interface{} // 开票状态(BOOL): 0-未开票; 1-已开票;
	InvoiceImg            interface{} // 电子发票图片
	InvoiceDatetime       interface{} // 开票时间
	InvoiceAddress        interface{} // 单位地址
	InvoicePhone          interface{} // 单位电话
	InvoiceBankname       interface{} // 开户银行
	InvoiceBankaccount    interface{} // 银行账号
	InvoiceContactName    interface{} // 收票人
	InvoiceContactArea    interface{} // 收票人地区
	InvoiceContactAddress interface{} // 收票详细地址
	UserIntl              interface{} // 国家编码
	UserMobile            interface{} // 手机号码(mobile)
	UserEmail             interface{} // 用户邮箱(email)
	OrderIsPaid           interface{} // 是否支付(BOOL): 0-未支付; 1-已支付;
	InvoiceTime           interface{} // 创建时间
	InvoiceCancel         interface{} // 是否取消(BOOL): 0-未取消; 1-取消;
}

type OrderInvoiceListInput struct {
	ml.BaseList
	Where OrderInvoice // 查询条件
}

type OrderInvoiceListOutput struct {
	Items   []*entity.OrderInvoice // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type OrderInvoiceListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
