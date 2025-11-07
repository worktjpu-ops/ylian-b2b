package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// OrderItem is the golang structure of table trade_order_item for DAO operations like Where/Data.
type OrderItem struct {
	g.Meta                       `orm:"table:trade_order_item, do:true"`
	OrderItemId                  interface{} // 编号
	OrderId                      interface{} // 订单编号
	BuyerId                      interface{} // 买家编号
	BuyerStoreId                 interface{} // 买家店铺编号
	StoreId                      interface{} // 卖家店铺编号
	ProductId                    interface{} // 产品编号
	ProductName                  interface{} // 商品名称
	ItemId                       interface{} // 货品编号
	ItemName                     interface{} // 商品名称
	CategoryId                   interface{} // 分类编号
	ItemCostPrice                interface{} // 成本价
	ItemUnitPrice                interface{} // 商品价格单价
	ItemUnitPoints               interface{} // 资源1单价
	ItemUnitSp                   interface{} // 资源2单价
	OrderItemSalePrice           interface{} // 商品实际成交价单价
	OrderItemQuantity            interface{} // 商品数量
	OrderItemInventoryLock       interface{} // 库存锁定(ENUM):1001-下单锁定;1002-支付锁定;
	OrderItemImage               interface{} // 商品图片
	OrderItemReturnNum           interface{} // 退货数量
	OrderItemReturnSubtotal      interface{} // 退款总额
	OrderItemReturnAgreeAmount   interface{} // 退款金额:同意额度
	OrderItemAmount              interface{} // 商品实际总金额: order_item_sale_price * order_item_quantity
	OrderItemDiscountAmount      interface{} // 优惠金额:只考虑单品的，订单及店铺总活动优惠不影响
	OrderItemAdjustFee           interface{} // 手工调整金额
	OrderItemPointsFee           interface{} // 积分费用
	OrderItemPointsAdd           interface{} // 赠送积分
	OrderItemPaymentAmount       interface{} // 实付金额: order_item_payment_amount =  order_item_amount - order_item_discount_amount - order_item_adjust_fee - order_item_point_fee
	OrderItemEvaluationStatus    interface{} // 评价状态(ENUM): 0-未评价;1-已评价;2-失效评价
	OrderItemCommissionRate      interface{} // 分佣金比例百分比
	OrderItemCommissionFee       interface{} // 佣金
	OrderItemCommissionFeeRefund interface{} // 退款佣金
	PolicyDiscountrate           interface{} // 价格策略折扣率
	OrderItemVoucher             interface{} // 分配优惠券额度
	OrderItemReduce              interface{} // 分配满减额度
	OrderItemNote                interface{} // 备注
	OrderItemFile                interface{} // 订单附件
	OrderItemConfirmFile         interface{} // 商家附件
	OrderItemConfirmStatus       interface{} // 买家确认状态(BOOL):0-为确认;1-已确认
	OrderItemSalerId             interface{} // 单品分销者编号
	ItemSrcId                    interface{} // 分销商品编号
	OrderItemSupplierSync        interface{} // 拆单同步状态(BOOL):0-未同步;1-已同步
	SrcOrderId                   interface{} // 来源订单
	OrderItemReturnAgreeNum      interface{} // 同意退货数量
	UnitId                       interface{} // 单位编码
	Version                      interface{} // 版本
	CreatedAt                    *gtime.Time // 创建时间
	UpdatedAt                    *gtime.Time // 跟新时间
	ReturnStateId                interface{} // 售后处理状态， 未申请售后-10(默认); 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;
}

type OrderItemListInput struct {
	ml.BaseList
	Where OrderItem // 查询条件
}

type OrderItemListOutput struct {
	Items   []*entity.OrderItem // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type OrderItemListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
