package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderBase is the golang structure of table trade_order_base for DAO operations like Where/Data.
type OrderBase struct {
	g.Meta             `orm:"table:trade_order_base, do:true"`
	OrderId            interface{} // 订单编号
	OrderNumber        interface{} // 订单编号
	OrderTime          *gtime.Time // 下单时间
	OrderProductAmount interface{} // 商品原价总和:商品发布原价
	OrderPaymentAmount interface{} // 应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee
	CurrencyId         interface{} // 货币编号
	CurrencySymbolLeft interface{} // 左符号
	BuyerId            interface{} // 买家编号
	BuyerStoreId       interface{} // 店铺编号
	StoreId            interface{} // 店铺编号
	StoreName          interface{} // 店铺名称
	BuyerNickname      interface{} // 买家昵称
	OrderStateId       interface{} // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	CreatedAt          *gtime.Time //
	UpdatedAt          *gtime.Time //
	ReturnStateId      interface{} // 售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）
	SellerId           interface{} // 供应商制单人
	SellerNickname     interface{} // 卖家昵称
	EmployeeId         interface{} // 供应商业务员
	EmployeeNickname   interface{} // 业务员昵称
}

type OrderBaseListInput struct {
	ml.BaseList
	Where OrderBase // 查询条件
}

type OrderBaseListOutput struct {
	Items   []*entity.OrderBase // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type OrderBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
