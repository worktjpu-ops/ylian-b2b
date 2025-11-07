package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 订单详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderDetailInput struct {
	StoreId            uint
	OrderId            string
	IsShowBuyerInfo    bool     `json:"is_show_buyer_info"`    // 是否展示客户详情，打印
	IsShowItemNumber   bool     `json:"is_show_item_number"`   // 是否展示商品编号，打印
	SelectOrderItemIds []uint64 `json:"select_order_item_ids"` // 打印选择商品编号
}
type SellerOrderDetailVo struct {
	SellerOrderVo
	Items          []*SellerOrderDetailItemVo   `json:"items"                             ` // 订单SKU
	Delivery       *entity.OrderDeliveryAddress `json:"delivery"     `                      // 配送地址
	LogItems       []*entity.OrderStateLog      `json:"log_items"    `                      //订单日志
	OrderRemark    []*entity.OrderNote          `json:"order_remark"`
	OrderMessage   []*entity.OrderNote          `json:"order_message"`
	BuyerStoreInfo *StoreInfoVo                 `json:"buyer_store_info"` // 买家店铺信息
}

type SellerOrderVo struct {
	// order_base
	OrderProductAmount float64          `json:"order_product_amount" ` // 商品原价总和:商品发布原价
	OrderPaymentAmount float64          `json:"order_payment_amount" ` // 应付金额:order_product_amount - order_discount_amount + order_shipping_fee - order_voucher_price - order_points_fee - order_adjust_fee
	ReturnStateId      uint             `json:"return_state_id"      ` // 退款状态(ENUM):未申请售后-10(默认); 售后申请等待商家处理-20; 售后成功-30; 售后关闭-40;
	SellerId           uint             `json:"seller_id"`             // 供应商制单人
	Seller             *entity.UserInfo `json:"seller" `               // 卖家昵称
	EmployeeId         uint             `json:"employee_id"`           // 供应商业务员
	Employee           *entity.UserInfo `json:"employee"`              // 业务员昵称
	BuyerId            uint             `json:"buyer_id" `             // 买家编号
	Buyer              *entity.UserInfo `json:"buyer"`                 // 买家昵称
	// order_info
	OrderId      string      `json:"order_id"                       ` // 订单编号
	OrderTitle   string      `json:"order_title"                    ` // 订单标题
	BuyerStoreId uint        `json:"buyer_store_id"                 ` // 买家店铺编号
	StoreId      uint        `json:"store_id"                       ` // 买家店铺编号
	CreatedAt    *gtime.Time `json:"created_at"                     ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"                     ` // 跟新时间

	OrderStateId uint   `json:"order_state_id"                 ` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	StateProcess string `json:"state_process"                  ` // 订单状态流程配置

	PaymentTypeId        uint        `json:"payment_type_id"                ` // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	PaymentTime          *gtime.Time `json:"payment_time"                   ` // 付款时间
	OrderIsReview        bool        `json:"order_is_review"                ` // 订单审核(BOOL):0-未审核;1-已审核;
	OrderFinanceReview   bool        `json:"order_finance_review"           ` // 财务状态(BOOL):0-未审核;1-已审核
	OrderIsPaid          uint        `json:"order_is_paid"                  ` // 付款状态(ENUM):3010-未付款;3011-付款待审核;3012-部分付款;3013-已付款
	OrderIsOut           uint        `json:"order_is_out"                   ` // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	OrderIsShipped       uint        `json:"order_is_shipped"               ` // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	OrderIsReceived      bool        `json:"order_is_received"              ` // 收货状态(BOOL):0-未收货;1-已收货
	OrderReceivedTime    *gtime.Time `json:"order_received_time"            ` // 订单签收时间
	OrderType            uint        `json:"order_type"                     ` // 订单类型(ENUM)
	DeliveryTypeId       uint        `json:"delivery_type_id"               ` // 配送方式
	SuggestWarehouseId   int64       `json:"suggest_warehouse_id"           ` // 订单优先发货仓库，发货时可以选择其他仓库
	ExpectedDeliveryTime *gtime.Time `json:"expected_delivery_time"         ` // 期望发货时间

	// order_data
	OrderRefundStatus uint    `json:"order_refund_status"            ` // 退款状态:0-是无退款;1-是部分退款;2-是全部退款
	OrderReturnStatus uint    `json:"order_return_status"            ` // 退货状态(ENUM):0-是无退货;1-是部分退货;2-是全部退货
	OrderShippingFee  float64 `json:"order_shipping_fee"             ` // 实际运费金额-卖家可修改
	//trade
	TradePaymentAmount float64 `json:"trade_payment_amount"        ` // 实付金额:在线支付金额,此为订单默认需要支付额度。

	RemainPayTime  int64        `json:"remain_pay_time"                   ` // 订单倒计时
	SellerStore    *StoreBaseVo `json:"seller_store"                      ` // 卖家店铺信息
	BuyerStore     *StoreBaseVo `json:"buyer_store"                       ` // 买家店铺信息
	StateProcessVo []uint       `json:"state_process_vo"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单详情sku
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderDetailSkuInput struct {
	StoreId     uint
	OrderId     string
	WarehouseId []int
}
type SellerOrderDetailItemVo struct {
	SellerOrderItemVo
	OrderIsOut       uint    `json:"order_is_out"                   `                        // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	BillItemQuantity float64 `json:"bill_item_quantity"      orm:"bill_item_quantity"      ` // 出库商品数量
	OrderIsShipped   uint    `json:"order_is_shipped"               `                        // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	ShipItemQuantity float64 `json:"ship_item_quantity"      orm:"ship_item_quantity"      ` // 发货商品数量

	WhItemQuantity float64               `json:"wh_item_quantity"              ` // 订单商品对应的库存数量
	WarehouseItem  *entity.WarehouseItem `json:"warehouse_item"                ` // 仓库商品
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单vo
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderItemInput struct {
	StoreId          uint
	OrderId          []string
	OrderItemId      []uint64
	WarehouseId      []int
	IsShowItemNumber bool `json:"is_show_item_number"` // 是否展示商品编号，打印
}

type SellerOrderItemVo struct {
	OrderId                 string           `json:"order_id"                         `    // 订单编号
	OrderItemId             uint64           `json:"order_item_id"                    `    // 编号
	BuyerId                 uint             `json:"buyer_id"                         `    // 买家编号
	BuyerStoreId            uint             `json:"buyer_store_id"                   `    // 买家店铺编号
	StoreId                 uint             `json:"store_id"                         `    // 卖家店铺编号
	ProductId               uint64           `json:"product_id"                          ` // 货品编号
	ItemId                  uint64           `json:"item_id"                          `    // 货品编号
	ItemName                string           `json:"item_name"                        `    // 商品名称
	UnitId                  uint             `json:"unit_id"                          `    // 单位编码
	CategoryId              uint             `json:"category_id"                      `    // 分类编号
	ItemCostPrice           float64          `json:"item_cost_price"                  `    // 成本价
	ItemUnitPrice           float64          `json:"item_unit_price"                  `    // 商品价格单价
	OrderItemSalePrice      float64          `json:"order_item_sale_price"            `    // 商品实际成交价单价
	OrderItemQuantity       float64          `json:"order_item_quantity"              `    // 商品数量
	OrderItemImage          string           `json:"order_item_image"                 `    // 商品图片
	OrderItemAmount         float64          `json:"order_item_amount"                `    // 商品实际总金额: order_item_sale_price * order_item_quantity
	OrderItemPaymentAmount  float64          `json:"order_item_payment_amount"        `    // 实付金额: order_item_payment_amount =  order_item_amount - order_item_discount_amount - order_item_adjust_fee - order_item_point_fee
	OrderItemDiscountAmount float64          `json:"order_item_discount_amount"       `    // 减免价格
	OrderItemNote           string           `json:"order_item_note"                  `    // 备注
	CreatedAt               *gtime.Time      `json:"created_at"    orm:"created_at"   `    // 创建时间
	UpdatedAt               *gtime.Time      `json:"updated_at"    orm:"updated_at"   `    // 跟新时间
	ItemInfo                *OrderItemInfoVo `json:"item_info"                        `    // 货品信息
	ItemNumber              string           `json:"item_number"                      `    // SKU商家编码:SKU商家编码为非必填项，若不填写，系统会自动生成一个SKU商家编码。is_show_item_number
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单列表
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderListInput struct {
	ml.BaseList
	TimeRange

	BuyerStoreId uint `json:"buyer_store_id"                 ` // 卖家店铺编号
	StoreId      uint `json:"store_id"                       ` // 买家店铺编号

	Search                string `json:"search"                         `         // 搜索
	SearchBuyerStore      string `json:"search_buyer_store"         v:"y_search"` // 搜索客户
	SearchBNote           string `json:"search_b_note"              v:"y_search"` // 搜索留言
	SearchSNote           string `json:"search_s_note"              v:"y_search"` // 搜索备注
	SearchExpressNum      string `json:"search_express_num"         v:"y_search"` // 搜索出货单
	SearchDeliveryAddress string `json:"search_delivery_address"    v:"y_search"` // 收货地址
	SearchSku             string `json:"search_sku"                 v:"y_search"` // 商品信息
	SearchSaleMan         string `json:"search_sale_man"            v:"y_search"` // 业务员
	SearchOrderCreator    string `json:"search_order_creator"       v:"y_search"` // 制单人
	SaleManId             []uint `json:"sale_man_id"                            ` // 业务员
	OrderCreatorId        []uint `json:"order_creator_id"                       ` // 制单人

	OrderId         []string      `json:"order_id"                       ` // 订单编号
	OrderStateId    []uint        `json:"order_state_id"                 ` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	ReturnStateId   []uint        `json:"return_state_id"`                 // 退货状态(LIST):3 未申请售后-10(默认); 售后申请等待商家处理-20; 售后成功-30; 售后关闭-40;
	DeliveryTypeId  []uint        `json:"delivery_type_id"`
	OrderIsOut      []uint        `json:"order_is_out"                   ` // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	OrderIsShipped  []uint        `json:"order_is_shipped"               ` // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	WhIsOut         uint          `json:"wh_is_out"`                       // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	WhIsShipped     uint          `json:"wh_is_shipped"`                   // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	PaymentTypeId   []uint        `json:"payment_type_id"`                 // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	ShipWareHouseId []uint        `json:"ship_ware_house_id"`
	WareHouseId     []uint        `json:"ware_house_id"`
	OrderType       OrderTypeEnum `json:"order_type"`

	IsBNote uint `json:"is_b_note"  d:"0"  v:"in:1,2" dc:"是否留言" `
	IsSNote uint `json:"is_s_note"  d:"0"  v:"in:1,2" dc:"是否备注" `

	Tag string `json:"tag"                        v:"in:ShippingWillExpired,ShippingExpired"`
}
type SellerOrderListVo struct {
	SellerOrderVo
	Delivery   *entity.OrderDeliveryAddress `json:"delivery"     ` // 配送地址
	Warehouses []*entity.WarehouseBase      `json:"warehouses"  `  // 配送地址
	Items      []*SellerOrderItemVo         `json:"items"`
	Remark     []*entity.OrderNote          `json:"remark"`  // 卖家备注
	Message    []*entity.OrderNote          `json:"message"` // 买家留言
}
type SellerOrderListOutput ml.Pagination[*SellerOrderListVo]

// ---------------------------------------------------------------------------------------------------------------------
// 订单报表
// ---------------------------------------------------------------------------------------------------------------------

// SellerOrderExportVo 订单报表
type SellerOrderExportVo struct {
	entity.OrderInfo
	OrderBase  *entity.OrderBase
	Delivery   *entity.OrderDeliveryAddress `json:"delivery"     ` // 配送地址
	Remark     []*entity.OrderNote          `json:"remark"`        // 卖家备注
	Message    []*entity.OrderNote          `json:"message"`       // 买家留言
	BuyerInfo  *entity.UserInfo             `json:"buyer_info"`
	BuyerStore *StoreBaseVo                 `json:"buyer_store"                       ` // 买家店铺信息
	Items      []*SellerOrderItemVo
	SkuMp      map[uint64]ProductStateEnum `json:"sku_mp"`
	LogisticMp map[uint64]float64          `json:"logistic_mp"`
	Logs       []*entity.OrderStateLog     `json:"logs"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 发货单列表
// ---------------------------------------------------------------------------------------------------------------------

type LogisticListInput struct {
	OrderId          string `json:"order_id"                       ` // 订单编号
	StoreId          uint   `json:"store_id"                       ` // 买家店铺编号
	LogisticId       string `json:"logistic_id"`                     // 出货单编号
	IsShowItemNumber bool   `json:"is_show_item_number"`             // 是否展示商品编号，打印
	IsShowDelivery   bool   `json:"is_show_delivery"`                // 是否展示配送地址, 打印
	IsShowBuyerStore bool   `json:"is_show_buyer_store"`             // 是否展示买家店铺信息, 打印
}

type LogisticListOutput struct {
	entity.OrderLogistics
	LogisticsInfo *LogisticsInfo      `json:"logistics_info"`
	ExpressBase   *entity.ExpressBase `json:"express_base"`
	List          []*LogisticListVo   `json:"list"`

	// 用于打印
	Delivery         *entity.OrderDeliveryAddress `json:"delivery"`           // 配送地址
	BuyerStore       *StoreBaseVo                 `json:"buyer_store" `       // 买家店铺信息
	OrderShippingFee float64                      `json:"order_shipping_fee"` // 实际运费金额-卖家可修改
	PayableAmount    float64                      `json:"payable_amount"`     // 应付金额
}

type LogisticListVo struct {
	entity.OrderLogisticsItem
	OrderItem *SellerOrderItemVo `json:"order_item"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 出库单列表
// ---------------------------------------------------------------------------------------------------------------------

type OrderStockListInput struct {
	Search           string `json:"search"`              // 搜索
	OrderId          string `json:"order_id"`            // 订单编号
	StoreId          uint   `json:"store_id"`            // 买家店铺编号
	StockBillId      string `json:"stock_bill_id"`       // 购货(退货)单编号
	IsShowItemNumber bool   `json:"is_show_item_number"` // 是否展示商品编号，打印
	IsShowDelivery   bool   `json:"is_show_delivery"`    // 是否展示配送地址, 打印
	IsShowBuyerStore bool   `json:"is_show_buyer_store"` // 是否展示买家店铺信息, 打印
}

type OrderStockListOutput struct {
	entity.StockBill
	Warehouse  *entity.WarehouseBase `json:"warehouse"`
	LogisticId string                `json:"logistic_id"` // 出货单编号
	List       []*OrderStockListVo   `json:"list"`

	Delivery         *entity.OrderDeliveryAddress `json:"delivery"`           // 配送地址
	BuyerStore       *StoreBaseVo                 `json:"buyer_store" `       // 买家店铺信息
	OrderShippingFee float64                      `json:"order_shipping_fee"` // 实际运费金额-卖家可修改
	PayableAmount    float64                      `json:"payable_amount"`     // 应付金额
}

type OrderStockListVo struct {
	entity.StockBillItem
	OrderItem     *SellerOrderItemVo    `json:"order_item"`
	WarehouseItem *entity.WarehouseItem `json:"warehouse_item"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单备注列表
// ---------------------------------------------------------------------------------------------------------------------

type OrderRemarkListInput struct {
	ml.BaseList
	TimeRange

	ObjId    string       `json:"obj_id"                         `
	StoreId  uint         `json:"store_id"                       ` // 买家店铺编号
	Search   string       `json:"search"                         ` // 搜索
	NoteType NoteTypeEnum `json:"note_type"`
}

type OrderRemarkListOutput ml.Pagination[*entity.OrderNote]

// ---------------------------------------------------------------------------------------------------------------------
// 收款记录
// ---------------------------------------------------------------------------------------------------------------------

type OrderConsumeRecordVo struct {
	entity.ConsumeRecord
	Bank *entity.StoreBankCard `json:"bank"`
}
type OrderConsumeTradeOutput struct {
	entity.ConsumeTrade
	BuyerStore *StoreBaseVo            `json:"buyer_store" ` // 买家店铺信息
	List       []*OrderConsumeRecordVo `json:"list"`

	OrderInfo            *entity.OrderInfo `json:"order_info"`
	SettledAmount        float64           `json:"settled_amount"`         // 已结算金额
	PendingReceiptAmount float64           `json:"pending_receipt_amount"` // 订单待收
	StateProcessVo       []uint            `json:"state_process_vo"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 退库单新增
// ---------------------------------------------------------------------------------------------------------------------

type PickReturnAddItem struct {
	ItemId          int64   `json:"item_id"`            // 商品编号
	UnitId          int64   `json:"unit_id"`            // 单位编号
	Quantity        float64 `json:"quantity"`           // 商品数量
	Price           float64 `json:"price"`              // 商品价格
	Remark          string  `json:"remark"`             // 备注
	StockBillItemId int64   `json:"stock_bill_item_id"` //
}

type PickReturnAddInput struct {
	PickReturnId string              `json:"pick_return_id"` // 出库退单编号
	OrderId      string              `json:"order_id"      ` // 订单编号
	StockBillId  string              `json:"stock_bill_id" ` // 出库单编号
	BuyerStoreId uint                `json:"buyer_store_id"` // 客户
	EmployeeId   uint                `json:"employee_id"`    // 业务员
	Remark       string              `json:"remark"`         // 备注
	UdId         int64               `json:"ud_id"`          // 收货地址编号
	Items        []PickReturnAddItem `json:"items"`

	StoreId  uint `json:"store_id"`
	SellerId uint `json:"seller_id"`
}

type PickReturnPayInput struct {
	PickReturnId     string      `json:"pick_return_id" v:"required#请输入出库退单编号"` // 出库退单编号
	PaymentChannelId uint        `json:"payment_channel_id"`                    // 支付渠道
	PaymentTypeId    uint        `json:"payment_type_id"`                       // 支付方式(ENUM):1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	BankID           int64       `json:"bank_id" `                              // 账户ID
	PayTime          *gtime.Time `json:"pay_time"`
	PayRemark        string      `json:"pay_remark"`
	PayAmount        float64     `json:"pay_amount"`
	PayDiscount      float64     `json:"pay_discount"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 退库单详情
// ---------------------------------------------------------------------------------------------------------------------

type PickReturnItemVo struct {
	entity.PickReturnItem
	SkuSpec  []*ISpecVo           `json:"sku_spec" `
	ItemUnit []*ProductItemUnitVo `json:"item_unit" `
}

type PickReturnDetail struct {
	entity.PickReturn
	BuyerStore       *StoreBaseVo                 `json:"buyer_store" ` // 买家店铺信息
	EmployeeNickname string                       `json:"employee_nickname"`
	Delivery         *entity.StoreShippingAddress `json:"delivery"`
	Items            []*PickReturnItemVo          `json:"items"`

	// 入库后
	StockBill     *entity.StockBill     `json:"stock_bill"`
	WarehouseBase *entity.WarehouseBase `json:"warehouse_base"`

	// 退款后
	RefundAmount        float64                 `json:"refund_amount"`         // 已退金额
	PendingRefundAmount float64                 `json:"pending_refund_amount"` // 待退金额
	ConsumeRecord       []*entity.ConsumeRecord `json:"consume_record"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 退库单列表
// ---------------------------------------------------------------------------------------------------------------------

type PickReturnListInput struct {
	ml.BaseList
	TimeRange

	OrderId      string `json:"order_id"                       ` // 订单编号
	StoreId      uint   `json:"store_id"                       ` // 买家店铺编号
	BuyerStoreId uint   `json:"buyer_store_id"`

	Search                string `json:"search"                 ` // 搜索
	SearchBuyerStore      string `json:"search_buyer_store"     ` // 搜索客户
	SearchNote            string `json:"search_note"          `   // 搜索备注
	SearchDeliveryAddress string `json:"search_delivery_address"` // 收货地址
	SearchSku             string `json:"search_sku"             ` // 商品信息
	SearchSaleMan         string `json:"search_sale_man"        ` // 业务员
	SearchCreator         string `json:"search_creator"         ` // 制单人

	State        []PkRnStateEnum        `json:"state"`
	ReceiveState []PkRnReceiveStateEnum `json:"receive_state"`
	PayState     []PkRnPayStateEnum     `json:"pay_state"`
}
type PickReturnListVo struct {
	entity.PickReturn
	BuyerStore *StoreBaseVo                 `json:"buyer_store" ` // 买家店铺信息
	Delivery   *entity.StoreShippingAddress `json:"delivery"`
	Remarks    []*entity.OrderNote          `json:"remarks"`
}
type PickReturnListOutput ml.Pagination[*PickReturnListVo]
