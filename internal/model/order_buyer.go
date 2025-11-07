package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 订单创建
// ---------------------------------------------------------------------------------------------------------------------

// OrderCartItem 购物车商品信息
type OrderCartItem struct {
	ProductId    int64   `json:"product_id"    orm:"product_id"    ` // 产品编号
	ItemId       int64   `json:"item_id"       orm:"item_id"       ` // 商品编号
	UnitId       int64   `json:"unit_id"       orm:"unit_id"       ` // 单位编号
	CartQuantity float64 `json:"cart_quantity" orm:"cart_quantity" ` // 购买商品数量

	SellerSpecifyPrice float64 `json:"seller_specify_price" ` // 购买商品价格，用于供应商下单

	Unit *entity.ProductItemUnit `json:"unit" orm:"-"`
}

// OrderAddExtra 下单扩展参数
type OrderAddExtra struct {
	BuyerId           uint          `json:"buyer_id"`       // 买家编号
	BuyerStoreId      uint          `json:"buyer_store_id"` // 买家店铺编号
	SellerId          uint          `json:"seller_id"`      // 卖家编号
	StoreId           uint          `json:"store_id"`       // 卖家店铺编号
	EmployeeId        uint          `json:"employee_id"`    // 卖家业务员
	SrcOrderId        string        `json:"src_order_id"`   // 订单来源
	OrderType         OrderTypeEnum `json:"order_type" `    // 订单类型
	OrderId           string        `json:"order_id"`       // 订单编号,用于供应商订单编辑
	IsUpdateAddress   bool
	IsNeedCustomerPay bool
}

// BuyerOrderAddInput 下单参数
type BuyerOrderAddInput struct {
	Extra *OrderAddExtra `json:"extra"` // 下单扩展参数

	Items          []*OrderCartItem `json:"items"  `          // SKU信息
	UdId           int64            `json:"ud_id" `           // 收货地址
	ActivityId     int64            `json:"activity_id" `     // 活动编号
	DeliveryTypeId DeliveryTypeEnum `json:"delivery_type_id"` // 配送方式
	DeliveryTime   *gtime.Time      `json:"delivery_time"`    // 交货时间
	PaymentTypeId  int64            `json:"payment_type_id"`  // 付款方式
	InvoiceId      int64            `json:"invoice_id" `      // 发票
	WarehouseId    int64            `json:"warehouse_id" `    // 仓库
	Message        string           `json:"message" `         // 买家留言
	Remark         string           `json:"remark" `          // 卖家备注
	Freight        float64          `json:"freight"`          // 运费
	// 订单信息
	Detail *OrderAddDetail
}

// OrderAddDetail 订单详情
type OrderAddDetail struct {
	Items                map[uint]map[int]*StoreItemForOrderVo `json:"items"`                 // 店铺信息
	OrderProductAmount   float64                               `json:"order_product_amount"`  // 商品原价总价
	OrderItemAmount      float64                               `json:"order_item_amount"`     // 单品优惠总价
	OrderMoneyAmount     float64                               `json:"order_money_amount"`    // 商品最终总价
	OrderFreightAmount   float64                               `json:"order_freight_amount"`  // 运费总价
	OrderDiscountAmount  float64                               `json:"order_discount_amount"` // 优惠总额度
	OrderPointsAmount    float64                               `json:"order_points_amount"`   // 订单需要总积分
	IsPaid               bool                                  `json:"is_paid"`               // 是否支付完成
	UserId               int64                                 `json:"user_id"`               // 买家编号
	KindId               uint                                  `json:"kind_id"`               // 类型编号
	Buyer                *entity.UserInfo                      `json:"user_info"`             // 卖家信息
	BuyerStore           *entity.StoreBase                     `json:"store_base"`            // 卖家店铺信息
	Seller               *entity.UserInfo                      `json:"seller"`                // 卖家信息
	SellerStore          *entity.StoreBase                     `json:"seller_store"`          // 卖家店铺信息
	Employee             *entity.UserInfo                      `json:"employee"`              // 卖家信息
	StoreDeliveryAddress *entity.StoreShippingAddress          `json:"user_delivery_address"` // 地址信息
}

// OrderAddOutput 添加订单输出
type OrderAddOutput struct {
	OrderProductAmount  float64          `json:"order_product_amount"`  // 商品原价总价
	OrderItemAmount     float64          `json:"order_item_amount"`     // 单品优惠总价
	OrderFreightAmount  float64          `json:"order_freight_amount"`  // 运费总价
	OrderDiscountAmount float64          `json:"order_discount_amount"` // 优惠总额度
	OrderMoneyAmount    float64          `json:"order_money_amount"`    // 商品最终总价
	OrderPointsAmount   float64          `json:"order_points_amount"`   // 订单需要总积分
	IsPaid              bool             `json:"is_paid"`               // 是否支付完成
	OrderIds            []string         `json:"order_ids"`             // 订单编号
	OrderToActivityMp   map[string]int64 `json:"order_activity_mp"`     // 订单活动映射
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderListInput struct {
	ml.BaseList
	TimeRange
	OrderId       []string `json:"order_id"                       ` // 订单编号
	Search        string   `json:"search"                         ` // 搜索
	BuyerStoreId  uint     `json:"buyer_store_id"                 ` // 卖家店铺编号
	StoreId       uint     `json:"store_id"                       ` // 买家店铺编号
	OrderStateId  []uint   `json:"order_state_id"                 ` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	ReturnStateId []uint   `json:"return_state_id"`                 // 退货状态(LIST):3 未申请售后-10(默认); 售后申请等待商家处理-20; 售后成功-30; 售后关闭-40;
}

type BuyerOrderListOutput struct {
	Items   []*BuyerOrderVo // 列表
	Page    int             // 分页号码
	Total   int             // 总页数
	Records int             // 数据总数
	Size    int             // 单页数量
}

type BuyerOrderVo struct {
	// order_base
	OrderProductAmount float64     `json:"order_product_amount" ` // 商品原价总和:商品发布原价
	OrderPaymentAmount float64     `json:"order_payment_amount" ` // 应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee
	CurrencyId         uint        `json:"currency_id"          ` // 货币编号
	CurrencySymbolLeft string      `json:"currency_symbol_left" ` // 左符号
	OrderTime          *gtime.Time `json:"order_time"           ` // 下单时间
	// order_info
	OrderId            string      `json:"order_id"                       ` // 订单编号
	OrderTitle         string      `json:"order_title"                    ` // 订单标题
	BuyerId            uint        `json:"buyer_id"                       ` // 买家编号
	BuyerStoreId       uint        `json:"buyer_store_id"                 ` // 买家店铺编号
	StoreId            uint        `json:"store_id"                       ` // 买家店铺编号
	CreateTime         uint64      `json:"create_time"                    ` // 下单时间:检索使用
	UpdateTime         uint64      `json:"update_time"                    ` // 当前状态的处理时间
	PaymentTypeId      uint        `json:"payment_type_id"                ` // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	PaymentTime        *gtime.Time `json:"payment_time"                   ` // 付款时间
	OrderStateId       uint        `json:"order_state_id"                 ` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	OrderIsReview      bool        `json:"order_is_review"                ` // 订单审核(BOOL):0-未审核;1-已审核;
	OrderFinanceReview bool        `json:"order_finance_review"           ` // 财务状态(BOOL):0-未审核;1-已审核
	OrderIsPaid        uint        `json:"order_is_paid"                  ` // 付款状态(ENUM):3010-未付款;3011-付款待审核;3012-部分付款;3013-已付款
	OrderIsOut         uint        `json:"order_is_out"                   ` // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	OrderIsShipped     uint        `json:"order_is_shipped"               ` // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	OrderIsReceived    bool        `json:"order_is_received"              ` // 收货状态(BOOL):0-未收货;1-已收货
	ReturnStateId      uint        `json:"return_state_id"                ` // 退款状态(ENUM):未申请售后-10(默认); 售后申请等待商家处理-20; 售后成功-30; 售后关闭-40;
	OrderReceivedTime  *gtime.Time `json:"order_received_time"            ` // 订单签收时间
	DeliveryTypeId     uint        `json:"delivery_type_id"               ` // 配送方式

	// order_data
	OrderRefundStatus uint `json:"order_refund_status"            ` // 退款状态:0-是无退款;1-是部分退款;2-是全部退款
	OrderReturnStatus uint `json:"order_return_status"            ` // 退货状态(ENUM):0-是无退货;1-是部分退货;2-是全部退货

	//trade
	TradePaymentAmount float64 `json:"trade_payment_amount"        ` // 实付金额:在线支付金额,此为订单默认需要支付额度。

	InvoiceFlag   bool                `json:"invoice_flag"                      ` // 发票标记
	IfBuyerCancel bool                `json:"if_buyer_cancel"                   ` // 是否可以取消
	RemainPayTime int64               `json:"remain_pay_time"                   ` // 订单倒计时
	Store         StoreBaseVo         `json:"store"                             ` // 卖家店铺信息
	BuyerStore    StoreBaseVo         `json:"buyer_store"                       ` // 买家店铺信息
	Items         []*BuyerOrderItemVo `json:"items"                             ` // 订单SKU

	SupportPaymentType    []uint  `json:"support_payment_type"              `    // 支持的支付方式
	SupportPaymentChannel []uint  `json:"support_payment_channel"              ` // 支持的支付渠道
	PayOnLineDiscount     float64 `json:"pay_on_line_discount"              `    // 在线支付优惠折扣
}

type BuyerOrderItemVo struct {
	OrderItemId             uint64                     `json:"order_item_id"                    `      // 编号
	OrderId                 string                     `json:"order_id"                         `      // 订单编号
	BuyerId                 uint                       `json:"buyer_id"                         `      // 买家编号
	BuyerStoreId            uint                       `json:"buyer_store_id"                   `      // 买家店铺编号
	StoreId                 uint                       `json:"store_id"                         `      // 卖家店铺编号
	ProductId               uint64                     `json:"product_id"                       `      // 产品编号
	ProductName             string                     `json:"product_name"                     `      // 商品名称
	ItemId                  uint64                     `json:"item_id"                          `      // 货品编号
	ItemName                string                     `json:"item_name"                        `      // 商品名称
	CategoryId              uint                       `json:"category_id"                      `      // 分类编号
	OrderItemSalePrice      float64                    `json:"order_item_sale_price"            `      // 商品实际成交价单价
	OrderItemQuantity       uint                       `json:"order_item_quantity"              `      // 商品数量
	OrderItemImage          string                     `json:"order_item_image"                 `      // 商品图片
	OrderItemReturnNum      uint                       `json:"order_item_return_num"            `      // 退货数量
	IsReceive               bool                       `json:"is_receive"`                             // 是否收货
	IsComment               bool                       `json:"is_comment"`                             // 是否评价
	IfReturn                bool                       `json:"if_return" gorm:"-"`                     // 是否可退货
	OrderItemPaymentAmount  float64                    `json:"order_item_payment_amount"            `  // 支付价格
	OrderItemDiscountAmount float64                    `json:"order_item_discount_amount"            ` // 减免价格
	UnitId                  uint                       `json:"unit_id"                    `            // 单位编码
	ItemInfo                *OrderItemInfoVo           `json:"item_info"`                              // 货品信息
	ItemLogistics           *entity.OrderLogisticsItem `json:"item_logistics"`                         // 物流信息
}

type OrderItemInfoVo struct {
	OrderItemId uint64               `json:"order_item_id" orm:"order_item_id" ` // 会员价编号
	SkuSpec     []*ISpecVo           `json:"sku_spec"      orm:"sku_spec"      ` // 商品规格
	ItemUnit    []*ProductItemUnitVo `json:"item_unit"     orm:"item_unit"     ` // 商品单位
	UnitName    string               `json:"unit_name"     orm:"unit_name"     ` // 单位名称
}

type BuyerOrderLogistics struct {
	entity.OrderLogistics
	Items []*entity.OrderLogisticsItem `json:"items"        ` //物流的商品发货信息
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单详情
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderDetailVo struct {
	BuyerOrderVo
	Delivery *entity.OrderDeliveryAddress `json:"delivery"     ` // 配送地址
	//Logistics    []*entity.OrderLogistics     `json:"logistics"        `                    // 订单物流
	Logistics    []*BuyerOrderLogistics  `json:"logistics"        `                    // 订单物流
	ConsumeTrade *entity.ConsumeTrade    `json:"consume_trade"                       ` // 交易数据
	LogItems     []*entity.OrderStateLog `json:"log_items"        `                    //订单日志
	OrderMessage []*entity.OrderNote     `json:"order_message"`
}

type BuyerAccountsPayableVo struct {
	OrderId   string       `json:"order_id"`
	StoreId   uint         `json:"store_id" orm:"buyer_store_id"`
	Store     *StoreBaseVo `json:"store"`
	CreatedAt *gtime.Time  `json:"create_time"`
	Amount    float64      `json:"amount"`
}

type BuyerAccountsPayableListInput struct {
	StoreId uint `json:"store_id"`
	PaginationInput
}

type BuyerAccountsPayableListOutput = ml.Pagination[*BuyerAccountsPayableVo]

type WalletOrderListInput struct {
	ml.BaseList
	Where   do.WalletOrder // 查询条件
	StoreId uint           `json:"store_id"`
	TimeRange
	Search         string   `json:"search"         v:"y_search"` // 搜索标题
	OrderId        []string `json:"order_id"                   ` // 充值、提现的订单编号
	TradeTypeId    []uint   `json:"trade_type_id"             `  // 1203-充值; 1204-提现;
	WithdrawState  []uint   `json:"withdraw_state"`              // 提现状态(ENUM):10-申请中;20-提现通过;30-驳回;40-打款完成
	RechargeIsPaid []uint   `json:"recharge_is_paid"`            // 付款状态(ENUM):3010-未付款;3013-已付款
}

type WalletOrderListOutput = ml.Pagination[*entity.WalletOrder]

type WalletOrderDetailInput struct {
	StoreId uint   `json:"store_id"`
	OrderId string `json:"order_id"`
}

type WalletOrderDetailOutput = entity.WalletOrder
