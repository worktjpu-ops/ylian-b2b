package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type OrderSubListInput struct {
	ml.BaseList
	Where do.OrderSub // 查询条件
}

type OrderSubListOutput struct {
	Items   []*entity.OrderSub // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type StockBillVo struct {
	entity.StockBill
	Items []*entity.StockBillItem `json:"items"          dc:"出库商品信息"        ` // 出库商品信息
}

type OrderItemVo struct {
	entity.OrderItem

	OrderItemCanRefundAmount float64  `json:"order_item_can_refund_amount"          dc:"最终在线支付金额(退款金额)"        ` // 最终在线支付金额(退款金额)
	ItemSavePrice            float64  `json:"item_save_price"          dc:"节省单价"        `                        // 节省单价
	IfReturn                 bool     `json:"if_return"          dc:"是否可退货"        `                             // 是否可退货
	ReturnIds                []string `json:"return_ids"          dc:"服务编号"        `                             // 服务编号
	ProductItemName          string   `json:"product_item_name"          dc:"Spec名称"        `                    // Spec名称
}

type OrderVo struct {
	entity.OrderInfo
	entity.OrderData

	//order_base
	OrderId            string      `json:"order_id"                       ` // 订单编号
	OrderNumber        string      `json:"order_number"         `           // 订单编号
	OrderTime          *gtime.Time `json:"order_time"           `           // 下单时间
	OrderProductAmount float64     `json:"order_product_amount" `           // 商品原价总和:商品发布原价
	OrderPaymentAmount float64     `json:"order_payment_amount" `           // 应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee
	CurrencyId         uint        `json:"currency_id"          `           // 货币编号
	CurrencySymbolLeft string      `json:"currency_symbol_left" `           // 左符号
	StoreName          string      `json:"store_name"           `           // 店铺名称
	UserNickname       string      `json:"user_nickname"        `           // 买家昵称

	//trade
	TradePaymentAmount float64 `json:"trade_payment_amount"        ` // 实付金额:在线支付金额,此为订单默认需要支付额度。

	Items          []*OrderItemVo               `json:"items"        `                          // 订单SKU
	Delivery       *entity.OrderDeliveryAddress `json:"delivery"     `                          //配送地址
	Logistics      []*entity.OrderLogistics     `json:"logistics"        `                      // 订单物流
	LogItems       []*entity.OrderStateLog      `json:"log_items"        `                      // 订单记录
	StockBill      []*StockBillVo               `json:"stock_bill"        `                     // 出库单
	ConsumeRecord  []*entity.ConsumeRecord      `json:"consume_record"        `                 // 支付记录
	ConsumeTrade   *entity.ConsumeTrade         `json:"consume_trade"                       `   // 交易数据
	WarehouseItems []*entity.WarehouseItem      `json:"warehouse_items"                       ` // 库存数据

	ReturnFlag     bool  `json:"return_flag"                       `      // 退款标记
	InvoiceIsApply bool  `json:"invoice_is_apply"                       ` // 发票标记
	RemainPayTime  int64 `json:"remain_pay_time"        `                 // 订单倒计时

	ActivityGroupbookingHistory *entity.ActivityGroupbookingHistory `json:"activity_groupbooking_history"                       ` // 拼团记录
	OrderIsGroupbookingSuccess  bool                                `json:"order_is_groupbooking_success"                       ` // 拼团记录
	IfBuyerCancel               bool                                `json:"if_buyer_cancel"                       `               // 是否可以取消

}

// CheckoutItemVo SKU信息
type CheckoutItemVo struct {
	CartId       uint64  `json:"cart_id" `       // 编号
	CartSelect   bool    `json:"cart_select" `   // 是否选中
	ItemId       uint64  `json:"item_id" `       // 商品编号
	CartQuantity float64 `json:"cart_quantity" ` // 购买商品数量
	CartType     uint    `json:"cart_type" `     // 购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销
	ActivityId   uint    `json:"activity_id" `   // 活动Id-加价购等等加入购物的需要提示
	StoreId      uint    `json:"store_id" `      // 店铺编号
	ChainId      uint    `json:"chain_id" `      // 门店编号
}

// CheckoutInput 结算预览
type CheckoutInput struct {
	Items          []*CheckoutItemVo `json:"items"  `           // SKU信息
	UserId         uint              `json:"user_id" `          // 买家编号
	UserNickname   string            `json:"user_nickname" `    // 买家昵称
	UdId           uint              `json:"ud_id" `            // 地址编号 或者 地址数据Map
	ChainId        uint              `json:"chain_id" `         // 下单门店
	ActivityId     uint              `json:"activity_id" `      // 活动编号
	GbId           uint              `json:"gb_id" `            // 拼团编号
	DeliveryTypeId uint              `json:"delivery_type_id"`  // 配送方式:5-自提;10-物流配送
	PaymentTypeId  uint              `json:"payment_type_id"`   // 付款方式
	Message        map[uint]string   `json:"message" `          // 消息
	UserVoucherIds []uint            `json:"user_voucher_ids" ` // 优惠券
	UserInvoiceId  uint              `json:"user_invoice_id" `  // 发票

	// 生成参数
	OrderType  uint   `json:"order_type" `  // 订单类型
	CalFreight bool   `json:"cal_freight" ` // 是否需要计算运费
	SrcOrderId string `json:"src_order_id"` // 供应商转单源订单
}

// CheckoutOutput 结算输出结构体
type CheckoutOutput struct {
	Items               []StoreItemForOrderVo       `json:"items"`                 // 店铺信息
	OrderProductAmount  float64                     `json:"order_product_amount"`  // 商品原价总价
	OrderItemAmount     float64                     `json:"order_item_amount"`     // 单品优惠总价
	OrderFreightAmount  float64                     `json:"order_freight_amount"`  // 运费总价
	OrderDiscountAmount float64                     `json:"order_discount_amount"` // 优惠总额度
	OrderMoneyAmount    float64                     `json:"order_money_amount"`    // 商品最终总价
	OrderPointsAmount   float64                     `json:"order_points_amount"`   // 订单需要总积分
	OrderSpAmount       float64                     `json:"order_sp_amount"`       // 订单需要总积分2
	IsPaid              bool                        `json:"is_paid"`               // 是否支付完成
	UserId              uint                        `json:"user_id"`               // 买家编号
	UserDeliveryAddress *entity.UserDeliveryAddress `json:"user_delivery_address"` // 地址信息
	In                  *CheckoutInput              `json:"in"`                    // 输入参数
}

// CartAddInput 结构体
type CartAddInput struct {
	CheckoutItemVo
	UserId uint `json:"user_id"` // 买家编号
}

// UserCartSelectInput struct
type UserCartSelectInput struct {
	Action     string `json:"action"`      // all:全部; store:店铺编号
	CartId     uint64 `json:"cart_id"`     // 编号
	StoreId    uint   `json:"store_id"`    // 店铺编号
	CartSelect bool   `json:"cart_select"` // 是否选中
	UserId     uint   `json:"user_id"`     // 用户编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 出库
// ---------------------------------------------------------------------------------------------------------------------

type PickingItem struct {
	OrderItemId      uint64  `json:"order_item_id"        dc:"订单SKU编号"  v:"required#请输入订单编号"` // 商品数量
	BillItemQuantity float64 `json:"bill_item_quantity"   dc:"商品数量"     v:"required#请输入商品数量"` // 商品数量
	BillItemPrice    float64 `json:"bill_item_price"      dc:"商品单价"`                          // 商品单价
	BillItemRemark   string  `json:"bill_item_remark"     dc:"备注"`                            // 备注
}

// OrderPickingInput 出库单
type OrderPickingInput struct {
	OrderId         string            `json:"order_id"                     dc:"订单编号"`   // 订单编号
	Items           []*PickingItem    `json:"items"                        dc:"出库商品信息"` // 出库商品信息
	BillTypeId      BillTypeEnum      `json:"bill_type_id"    d:"2700"     dc:"业务类型"`   // 业务类型
	TransportTypeId TransportTypeEnum `json:"transport_type_id"  d:"2751"  dc:"库存类型"`   //
	StockBillDate   *gtime.Time       `json:"stock_bill_date"       `                   // 单据日期
	BillRemark      string            `json:"bill_remark"                  dc:"单据备注"`   // 单据备注
	WarehouseId     int               `json:"warehouse_id"    d:"0"        dc:"地址编号"`   // 地址编号
	WarehouseFlag   bool              `json:"warehouse_flag"`                           // 仓库标记,true-必须指定仓库，false-默认仓库

	StoreId  uint `json:"store_id"`  // 店铺编号
	SellerId uint `json:"seller_id"` // 卖家编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 发货
// ---------------------------------------------------------------------------------------------------------------------

type LogisticsAddress struct {
	AddressType LAddressTypeEnum `json:"address_type" ` // 地址类型：shipping 发货地址；return 退货地址
	Name        string           `json:"name"         ` // 联系人
	Intl        string           `json:"intl"         ` // 国家编码
	Mobile      string           `json:"mobile"       ` // 手机号码
	Telephone   string           `json:"telephone"    ` // 联系电话
	ProvinceId  int64            `json:"province_id"  ` // 省编号
	Province    string           `json:"province"     ` // 省份
	CityId      int64            `json:"city_id"      ` // 市编号
	City        string           `json:"city"         ` // 市
	CountyId    int64            `json:"county_id"    ` // 县
	County      string           `json:"county"       ` // 县区
	Address     string           `json:"address"      ` // 详细地址
	Postalcode  string           `json:"postalcode"   ` // 邮政编码
}
type ShippingItem struct {
	OrderItemId  int64            `json:"order_item_id"     v:"required#请输入订单编号"`                 // 订单项编号
	Remark       string           `json:"remark"            `                                     // 备注
	ShippingType ShippingTypeEnum `json:"shipping_type"     v:"required|in:all,part#请输入发货类型"`     // 发货类型：all 全部发货；part 部分发货
	Quantity     float64          `json:"quantity"          v:"required|min:0#请输入发货数量|发货数量不能少于0"` // 发货数量
}
type LogisticsInfo struct {
	ExpressId   uint   `json:"express_id"`    // 快递公司
	ExpressNum  string `json:"express_num" `  // 出货单号
	ExpressName string `json:"express_name" ` // 出货单号

	CarNo  int64 `json:"car_no"` // 车牌号
	Driver int64 `json:"driver"` // 司机
}

// OrderShippingInput 发货
type OrderShippingInput struct {
	OrderLogisticAddInput

	ShippingAddress *LogisticsAddress `json:"shipping_address"`
	Info            *LogisticsInfo    `json:"info"                     v:"required-if:delivery_type_id,10#请输入物流信息"` // 物流信息
	LogisticsRemark string            `json:"logistics_remark"         v:"y_remark"`                                // 备注
	DeliveryTypeId  DeliveryTypeEnum  `json:"delivery_type_id" d:"20"  v:"required#请输入配送方式"`                        //dc:"配送方式:20-无需物流，10-快递发货，11 自有物流"
}

// OrderLogisticAddInput 创建出货单
type OrderLogisticAddInput struct {
	OrderId       string            `json:"order_id"        v:"required#请输入订单编号"` // 订单编号
	Item          []*ShippingItem   `json:"item"            v:"required#请输入发货商品"` // 发货商品信息
	LogisticState LogisticStateEnum `json:"logistic_state"`                       // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	StockBillId   string            `json:"stock_bill_id"   `                     // 出库单编号

	StoreId  uint `json:"store_id"`  // 卖家店铺编号
	SellerId uint `json:"seller_id"` // 卖家编号
}

// OrderLogisticShippingInput 出货单发货
type OrderLogisticShippingInput struct {
	OrderId         string            `json:"order_id"                 v:"required#请输入订单编号"`  // 订单编号
	LogisticId      string            `json:"logistic_id"              v:"required#请输入出货单编号"` // 出货单编号
	LogisticState   LogisticStateEnum `json:"logistic_state"`                                 // 出货单状态：pending 待发货，shipped 已发货，cancel 废弃
	ShippingAddress *LogisticsAddress `json:"shipping_address"`
	Info            *LogisticsInfo    `json:"info"`                                          // 物流信息
	LogisticsRemark string            `json:"logistics_remark"`                              // 备注
	DeliveryTypeId  DeliveryTypeEnum  `json:"delivery_type_id" d:"20"  v:"required#请输入配送方式"` //dc:"配送方式:20-无需物流，10-快递发货，11 自有物流"

	StoreId  uint `json:"store_id"`  // 卖家店铺编号
	SellerId uint `json:"seller_id"` // 卖家编号
}

// ---------------------------------------------------------------------------------------------------------------------
// 收货
// ---------------------------------------------------------------------------------------------------------------------

type ReceiveItem struct {
	ProductId       uint64 `json:"product_id"         dc:"商品编号"       ` // 商品编号
	ItemId          uint64 `json:"item_id"   dc:"订单SKU编号"      `        // 商品数量
	ReceiveQuantity int    `json:"receive_quantity"   dc:"商品数量"      `  // 商品数量
}

// OrderReceiveInput 出库审核
type OrderReceiveInput struct {
	OrderId        string         `json:"order_id"     dc:"订单编号"           `                               // 订单编号
	Items          []*ReceiveItem `json:"items"        dc:"商品收货信息"        `                                // 出库商品信息
	ReceiveFlag    bool           `json:"receive_flag" d:"false"  dc:"出库标记:true-默认全出， false-指定出库"        ` //
	OrderStateNote string         `json:"order_state_node"`                                                //
}

// ---------------------------------------------------------------------------------------------------------------------
// 状态回退
// ---------------------------------------------------------------------------------------------------------------------

type OrderStatReBackInput struct {
	OrderId      string `json:"order_id"`
	Reason       string `json:"reason"`
	OrderStateId uint   `json:"order_state_id"`
	StoreId      uint   `json:"store_id"`
}

// ---------------------------------------------------------------------------------------------------------------------
//
// ---------------------------------------------------------------------------------------------------------------------

// OrderNumInput 订单信息表分页查询
type OrderNumInput struct {
	OrderTitle   string `json:"order_title"`    // 订单标题
	StoreId      uint   `json:"store_id"`       // 卖家店铺编号
	SubsiteId    uint   `json:"subsite_id"`     // 所属分站:0-总站
	UserId       uint   `json:"user_id"`        // 买家编号
	KindId       uint   `json:"kind_id"`        // 订单种类(ENUM): 1201-实物 ; 1202-教育类 ; 1203-电子卡券  ; 1204-其它
	OrderStateId uint   `json:"order_state_id"` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	UserNickname string `json:"user_nickname"`  // 买家昵称
	OrderStime   int64  `json:"order_stime"`    // 下单时间
	OrderEtime   int64  `json:"order_etime"`    // 下单时间
}

// OrderNumOutput 订单数量
type OrderNumOutput struct {
	FinNum                int64 `json:"fin_num"`                  // 完成订单数
	FinNumEntity          int64 `json:"fin_num_entity"`           // 完成订单数-实物
	FinNumV               int64 `json:"fin_num_v"`                // 完成订单数-虚拟
	CancelNum             int64 `json:"cancel_num"`               // 取消订单数
	CancelNumEntity       int64 `json:"cancel_num_entity"`        // 取消订单数-实物
	CancelNumV            int64 `json:"cancel_num_v"`             // 取消订单数-虚拟
	WaitShippingNum       int64 `json:"wait_shipping_num"`        // 待发货货订单数
	WaitShippingNumEntity int64 `json:"wait_shipping_num_entity"` // 待发货货订单数-实物
	WaitShippingNumV      int64 `json:"wait_shipping_num_v"`      // 待发货货订单数-虚拟
	ShipNum               int64 `json:"ship_num"`                 // 已发货订单数
	ShipNumEntity         int64 `json:"ship_num_entity"`          // 已发货订单数-实物
	ShipNumV              int64 `json:"ship_num_v"`               // 已发货订单数-虚拟
	WaitPayNum            int64 `json:"wait_pay_num"`             // 等待支付订单数
	WaitPayNumEntity      int64 `json:"wait_pay_num_entity"`      // 等待支付订单数-实物
	WaitPayNumV           int64 `json:"wait_pay_num_v"`           // 等待支付订单数-虚拟
	ReturningNum          int64 `json:"returning_num"`            // 售后订单数
}

// StatOrderBuyerStore 买家店铺订单统计
type StatOrderBuyerStore struct {
	ItemId            uint64 `json:"item_id"`             // 商品编号
	BuyerStoreId      uint   `json:"buyer_store_id"`      // 买家店铺编号
	OrderItemQuantity uint64 `json:"order_item_quantity"` // 商品数量
}

// StatOrderTradeCount 统计交易次数
type StatOrderTradeCount struct {
	StoreId      uint   `json:"store_id"`       // 买家店铺编号
	BuyerStoreId uint   `json:"buyer_store_id"` // 买家店铺编号
	TradeNum     uint64 `json:"trade_num"`      // 交易次数
}

// StatOrderSkuNum 统计交易商品数量
type StatOrderSkuNum struct {
	StoreId           uint    `json:"store_id"`            // 买家店铺编号
	ItemId            int64   `json:"item_id"`             // 商品编号
	ProductId         int64   `json:"product_id"`          // 商品编号
	OrderItemQuantity float64 `json:"order_item_quantity"` // 商品数量
}
