package model

import (
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

type TimelineInput struct {
	Stime int64 `json:"stime"  where:"GE"     ` // 开始时间
	Etime int64 `json:"etime"  where:"LE"     ` // 截止时间
}

type TimelineOutput struct {
	Time string `json:"time"     `
	Num  int    `json:"num"    `
}

// AnalyticsOrderInput 后台DashBoard
type AnalyticsOrderInput struct {
	TimelineInput

	CategoryId   int64  `json:"category_id" dc:"分类编号"`    // 分类编号
	ProductName  string `json:"product_name" dc:"产品名称"`   // 产品名称
	ProductId    int64  `json:"product_id" dc:"产品编号"`     // 产品编号
	OrderStateId []uint `json:"order_state_id" dc:"订单状态"` // 订单状态
	OrderIsPaid  []uint `json:"order_is_paid" dc:"支付状态"`  // 支付状态
	StoreId      uint   `json:"store_id" dc:"店铺编号"`       // 店铺编号
	StoreType    uint   `json:"store_type" dc:"店铺类型"`     // 店铺类型
	KindId       uint   `json:"kind_id" dc:"订单类型"`        // 订单类型
	UserId       uint   `json:"user_id" dc:"用户编号"`        // 用户编号
}

// AnalyticsOrderItemNumOutput 商品销售统计
type AnalyticsOrderItemNumOutput struct {
	ProductId                    int64   `json:"product_id"                v:"required#产品编号"`           // 产品编号
	ProductName                  string  `json:"product_name"              v:"required#商品名称"`           // 商品名称
	ItemId                       int64   `json:"item_id"                   v:"required#货品编号"`           // 货品编号
	ItemName                     string  `json:"item_name"                 v:"required#商品名称"`           // 商品名称
	CategoryId                   int     `json:"category_id"               v:"required#分类编号"`           // 分类编号
	ItemCostPrice                float64 `json:"item_cost_price"           v:"required#成本价"`            // 成本价
	ItemUnitPrice                float64 `json:"item_unit_price"           v:"required#商品价格单价"`         // 商品价格单价
	ItemUnitPoints               float64 `json:"item_unit_points"          v:"required#资源1单价"`          // 资源1单价
	ItemUnitSp                   float64 `json:"item_unit_sp"              v:"required#资源2单价"`          // 资源2单价
	OrderItemSalePrice           float64 `json:"order_item_sale_price"     v:"required#商品实际成交价单价"`      // 商品实际成交价单价
	OrderItemQuantity            int     `json:"order_item_quantity"       v:"required#商品数量"`           // 商品数量
	OrderItemImage               string  `json:"order_item_image"          v:"required#商品图片"`           // 商品图片
	OrderItemReturnNum           int     `json:"order_item_return_num"      v:"required#退货数量"`          // 退货数量
	OrderItemReturnSubtotal      float64 `json:"order_item_return_subtotal" v:"required#退款总额"`          // 退款总额
	OrderItemReturnAgreeAmount   float64 `json:"order_item_return_agree_amount" v:"required#退款金额:同意额度"` // 退款金额:同意额度
	OrderItemAmount              float64 `json:"order_item_amount"         v:"required#商品实际总金额"`        // 商品实际总金额
	OrderItemDiscountAmount      float64 `json:"order_item_discount_amount" v:"required#优惠金额"`          // 优惠金额
	OrderItemAdjustFee           float64 `json:"order_item_adjust_fee"     v:"required#手工调整金额"`         // 手工调整金额
	OrderItemPointsFee           float64 `json:"order_item_points_fee"     v:"required#积分费用"`           // 积分费用
	OrderItemPointsAdd           float64 `json:"order_item_points_add"     v:"required#赠送积分"`           // 赠送积分
	OrderItemPaymentAmount       float64 `json:"order_item_payment_amount" v:"required#实付金额"`           // 实付金额
	OrderItemEvaluationStatus    bool    `json:"order_item_evaluation_status" v:"required#评价状态(ENUM)"`  // 评价状态(ENUM)
	ActivityTypeId               int     `json:"activity_type_id"          v:"required#活动类型(ENUM)"`     // 活动类型(ENUM)
	ActivityId                   int     `json:"activity_id"               v:"required#促销活动ID"`         // 促销活动ID
	ActivityCode                 string  `json:"activity_code"             v:"required#礼包活动对应兑换码code"`  // 礼包活动对应兑换码code
	OrderItemCommissionRate      float64 `json:"order_item_commission_rate" v:"required#分佣金比例百分比"`      // 分佣金比例百分比
	OrderItemCommissionFee       float64 `json:"order_item_commission_fee"  v:"required#佣金"`            // 佣金
	OrderItemCommissionFeeRefund float64 `json:"order_item_commission_fee_refund" v:"required#退款佣金"`    // 退款佣金
	PolicyDiscountrate           float64 `json:"policy_discountrate"       v:"required#价格策略折扣率"`        // 价格策略折扣率
	OrderItemVoucher             float64 `json:"order_item_voucher"        v:"required#分配优惠券额度"`        // 分配优惠券额度
	OrderItemReduce              float64 `json:"order_item_reduce"         v:"required#分配满减额度"`         // 分配满减额度
	OrderItemReturnAgreeNum      int     `json:"order_item_return_agree_num" v:"required#同意退货数量"`       // 同意退货数量
	OrderItemAmountSum           float64 `json:"order_item_amount_sum"     v:"required#统计数量"`           // 统计数量
	Num                          int64   `json:"num"                       v:"required#统计数量"`           // 统计数量
}

// AnalyticsOrderTopUserVo Top10的供应商和采购商
type AnalyticsOrderTopUserVo struct {
	StoreId          uint    `json:"store_id" dc:"供应商编号"`
	BuyerStoreId     uint    `json:"buyer_store_id" dc:"采购商编号"`
	TotalOrderAmount float64 `json:"total_order_amount"`
	StoreName        string  `json:"store_name" dc:"名称"`
}

type AnalyticsOrderTopUserOutput = []*AnalyticsOrderTopUserVo

type AnalyticsOrderTopUserInput struct {
	TimeRange
	PaginationInput
}

type TagListVo struct {
	TagId    uint   `json:"tag_id" dc:"标签序号"`
	TagName  string `json:"tag_name" dc:"标签名称"`
	TagState bool   `json:"tag_state" dc:"标签状态"`
}

type TagListOutput = ml.Pagination[*TagListVo]

type TagListInput struct {
	StoreType uint `json:"store_type" dc:"标签类型"`
	PaginationInput
}

type DashBoardTimelineOutput struct {
	OrderTimeLine []*TimelineOutput `json:"order_time_line"` // 最近一周订单增长数据
	UserTimeLine  []*TimelineOutput `json:"user_time_line"`  // 最近一周订单用户数据
	PtTimeLine    []*TimelineOutput `json:"pt_time_line" `   // 最近一周订单商品数据
	PayTimeLine   []*TimelineOutput `json:"pay_time_line"`   // 最近一周销售额增长数据
}

type AnalyticsNumVo struct {
	Current interface{} `json:"current"     ` //本周期
	Pre     interface{} `json:"pre"    `      //上个周期
	Daym2m  interface{} `json:"daym2m"    `   //周期环比
}

type AnalyticsNumOutput AnalyticsNumVo

type AmountVo struct {
	Time   string      `json:"time"`   // 时间
	Amount interface{} `json:"amount"` // 金额
}

// AdminDashBoardRes 仪表板看板对象
type AdminDashBoardVo struct {
	TradeAmount                      int64   `json:"trade_amount" description:"总交易额"`
	TradeAmountIncreaseRate          float64 `json:"trade_amount_increase_rate" description:"总交易额增长率"`
	OrderFinishNum                   int64   `json:"order_finish_num" description:"总成交"`
	OrderFinishNumIncreaseRate       float64 `json:"order_finish_num_increase_rate" description:"总成交增长率"`
	UserCertificationNum             int64   `json:"user_certification_num" description:"会员总数"`
	UserCertificationNumIncreaseRate float64 `json:"user_certification_num_increase_rate" description:"会员总数增长率"`
	OrderNum                         int64   `json:"order_num" description:"订单总量"`
	OrderNumIncreaseRate             float64 `json:"order_num_increase_rate" description:"订单总量增长率"`
}

// OrderItemNumTimelineInput 订单商品统计
type OrderItemNumTimelineInput struct {
	TimelineInput

	CategoryId  int64   `json:"category_id" dc:"分类编号"`  // 分类编号
	ProductName string  `json:"product_name" dc:"产品名称"` // 产品名称
	ProductId   int64   `json:"product_id" dc:"产品编号"`   // 产品编号
	ItemId      []int64 `json:"item_id" dc:"SKU编号"`     // SKU编号
	StoreId     uint    `json:"store_id" dc:"店铺编号"`     // 店铺编号
	StoreType   uint    `json:"store_type" dc:"店铺类型"`   // 店铺类型
	KindId      uint    `json:"kind_id" dc:"订单类型"`      // 订单类型
}

// AnalyticsProductInput 后台DashBoard
type AnalyticsProductInput struct {
	TimelineInput

	CategoryId     int64  `json:"category_id" dc:"分类编号"`      // 分类编号
	ProductName    string `json:"product_name" dc:"产品名称"`     // 产品名称
	StoreId        uint   `json:"store_id" dc:"店铺编号"`         // 店铺编号
	StoreType      uint   `json:"store_type" dc:"店铺类型"`       // 店铺类型
	ProductStateId uint   `json:"product_state_id" dc:"商品状态"` // 商品状态
}

type AccessItemTimelineInput struct {
	TimelineInput

	ItemId int64 `json:"item_id" dc:"SKU编号"` // SKU编号
}

// AnalyticsAccessItemOutput 商品浏览统计
type AnalyticsAccessItemOutput struct {
	ProductId     int64   `json:"product_id" dc:"产品编号"`      // 产品编号
	ProductName   string  `json:"product_name" dc:"商品名称"`    // 商品名称
	ItemId        int64   `json:"item_id" dc:"货品编号"`         // 货品编号
	ItemName      string  `json:"item_name" dc:"商品名称"`       // 商品名称
	ItemUnitPrice float64 `json:"item_unit_price" dc:"商品价格"` // 商品价格
	Num           int64   `json:"num" dc:"浏览量"`              // 浏览量
}

// AnalyticsReturnInput 后台DashBoard
type AnalyticsReturnInput struct {
	TimelineInput

	ProductName   string `json:"product_name" dc:"产品名称"`                                                                               // 产品名称
	ProductId     int64  `json:"product_id" dc:"产品编号"`                                                                                 // 产品编号
	ReturnStateId []uint `json:"return_state_id" dc:"卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-【客户】收款确认;3125-完成"` // 卖家处理状态
	StoreId       uint   `json:"store_id" dc:"店铺编号"`                                                                                   // 店铺编号
	StoreType     uint   `json:"store_type" dc:"店铺类型"`                                                                                 // 店铺类型
}

// AnalyticsSellerOrderInfoVo 看数据订单信息
type AnalyticsSellerOrderInfoVo struct {
	StoreId     uint         `json:"store_id,omitempty" orm:"buyer_store_id"`
	OrderId     string       `json:"order_id,omitempty"`
	Store       *StoreBaseVo `json:"store,omitempty"`
	OrderAmount float64      `json:"order_amount,omitempty" orm:"order_amount"`
	CreateAt    string       `json:"create_at,omitempty" orm:"created_at"`
}

// AnalyticsBuyerOrderInfoVo 看数据订单信息
type AnalyticsBuyerOrderInfoVo struct {
	BuyerStoreId uint         `json:"buyer_store_id,omitempty" orm:"buyer_store_id"`
	OrderId      string       `json:"order_id,omitempty"`
	Store        *StoreBaseVo `json:"store,omitempty"`
	OrderAmount  float64      `json:"order_amount,omitempty" orm:"order_amount"`
	CreateAt     string       `json:"create_at,omitempty" orm:"created_at"`
}

type AnalyticsTradeUserInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	PaginationInput
}

type AnalyticsTradeUserOutput = ml.Pagination[*AnalyticsSellerOrderInfoVo]

// AnalyticsOrderInfoVo 订单信息
type AnalyticsOrderInfoVo struct {
	// order_info
	OrderId             string      `json:"order_id,omitempty"`                                          //订单编号
	OrderIsSettlemented bool        `json:"order_is_settlemented"                             `          // 订单是否结算
	OrderSettlementTime *gtime.Time `json:"order_settlement_time,omitempty" orm:"order_settlement_time"` // 订单结算时间
	PaymentTypeId       uint        `json:"payment_type_id"                `                             // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	PaymentTime         *gtime.Time `json:"payment_time"                   `                             // 付款时间
	OrderIsPaid         uint        `json:"order_is_paid"                  `                             // 付款状态(ENUM):3010-未付款;3011-付款待审核;3012-部分付款;3013-已付款
}

// AnalyticsOrderItemVo 订单商品
type AnalyticsOrderItemVo struct {
	OrderId                 string  `json:"order_id"                         `         // 订单编号
	ItemName                string  `json:"item_name"                        `         // 商品名称
	OrderItemSalePrice      float64 `json:"order_item_sale_price"            `         // 商品实际成交价单价
	OrderItemQuantity       uint    `json:"order_item_quantity"              `         // 商品数量
	OrderItemPaymentAmount  float64 `json:"order_item_payment_amount"        `         // 实付金额
	OrderItemReturnNum      uint    `json:"order_item_return_num"            `         // 退货数量
	OrderItemReturnSubtotal float64 `json:"order_item_return_subtotal"               ` // 退款总额
}

// AnalyticsOrderDetailVo 订单详情
type AnalyticsOrderDetailVo struct {
	OrderInfo  AnalyticsOrderInfoVo   `json:"order_info"`
	OrderItems []AnalyticsOrderItemVo `json:"order_items"`
}

type AnalyticsOrderManageVo struct {
	OrderId            string       `json:"order_id,omitempty"`                                        //订单编号
	OrderTime          string       `json:"order_time,omitempty"`                                      //下单时间
	OrderPaymentAmount float64      `json:"order_payment_amount,omitempty" orm:"order_payment_amount"` //应付金额
	BuyerStoreId       uint         `json:"buyer_store_id,omitempty" orm:"buyer_store_id"`             //采购商ID
	BuyerStore         *StoreBaseVo `json:"buyer_store,omitempty"`
	StoreId            uint         `json:"store_id,omitempty" orm:"store_id"` //供应商ID
	Store              *StoreBaseVo `json:"store,omitempty"`
	OrderStateId       uint         `json:"order_state_id,omitempty" orm:"order_state_id"`
	UpdateAt           string       `json:"update_at,omitempty" orm:"updated_at"` //更新时间
	ReturnStateId      uint         `json:"return_state_id,omitempty" orm:"return_state_id"`
}

type AnalyticsOrderManageInput struct {
	TimeRange
	PaginationInput
}

type AnalyticsOrderManageOutput = ml.Pagination[*AnalyticsOrderManageVo]

type AnalyticsFinanceInfoVo struct {
	OrderId  string  `json:"order_id,omitempty"`
	Amount   float64 `json:"amount,omitempty" orm:"amount"`
	Status   string  `json:"status,omitempty" orm:"status"`
	UpdateAt string  `json:"update_at,omitempty" orm:"updated_at"`
}

type AnalyticsFinanceInput struct {
	StoreId uint `json:"store_id"`
	PaginationInput
}

type AnalyticsFinanceOutput = ml.Pagination[*AnalyticsFinanceInfoVo]

type AnalyticsTradeAmountVo struct {
	OrderAmount float64 `json:"order_amount,omitempty" orm:"order_amount"`
}

type AnalyticsTradeNumVo struct {
	Count int `json:"count"`
}

type AnalyticsTotalTradeUserInput struct {
	TimeRange
}

type AnalyticsActiveUserVo struct {
	Count int `json:"count"`
}

type AnalyticsTotalTradeUserOutput = AnalyticsActiveUserVo

type AnalyticsTotalTradeAmountOutput = AnalyticsTradeAmountVo

type AnalyticsTotalTradeNumOutput = AnalyticsTradeNumVo

type AnalyticsCountItem struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type AnalyticsTradeUserCountInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsTradeUserCountOutput = []*AnalyticsCountItem

type AnalyticsSellerFollowMeInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	PaginationInput
}

type SellerFollowMe struct {
	StoreId  uint         `json:"store_id" orm:"buyer_store_id"`
	Store    *StoreBaseVo `json:"store"`
	CreateAt string       `json:"create_at" orm:"created_at"`
}

type AnalyticsSellerFollowMeOutput = ml.Pagination[*SellerFollowMe]

type AnalyticsSellerFollowMeCountInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsSellerFollowMeCountOutput = []*AnalyticsCountItem

type AnalyticsSellerBrowseMeInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	PaginationInput
}

type AnalyticsSellerBrowseMeOutput = ml.Pagination[*SellerFollowMe]

type SellerStockWarn struct {
	ItemId             uint64 `json:"item_id"              ` // 商品编号-SKU编号
	ItemName           string `json:"item_name"            ` // 副标题(DOT):SKU名称
	ItemQuantity       uint   `json:"item_quantity"        ` // 商品库存
	ItemQuantityFrozen uint   `json:"item_quantity_frozen" ` // 商品冻结库存
	ItemWarnQuantity   uint   `json:"item_warn_quantity"   ` // 库存预警值
}

type AnalyticsSellerStockWarnInput struct {
	StoreId uint `json:"store_id"`
	PaginationInput
}

type AnalyticsSellerStockWarnOutput = ml.Pagination[*SellerStockWarn]

// AnalyticsSellerOrderWaitShippingCountInput 待发货
type AnalyticsSellerOrderWaitShippingCountInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsSellerOrderWaitShippingCountOutput = []*AnalyticsCountItem

type AnalyticsSellerOrderWaitShippingInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	PaginationInput
}

type AnalyticsSellerOrderWaitShippingOutput = ml.Pagination[*AnalyticsSellerOrderInfoVo]

// AnalyticsSellerOrderReceivableCountInput 待发货
type AnalyticsSellerOrderReceivableCountInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsSellerOrderReceivableCountOutput = []*AnalyticsCountItem

type AnalyticsSellerOrderReceivableInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	PaginationInput
}

type AnalyticsSellerOrderReceivableOutput = ml.Pagination[*AnalyticsSellerOrderInfoVo]

// AnalyticsSellerOrderReceivableAmountCountInput 应收账款-按订单额
type AnalyticsSellerOrderReceivableAmountCountInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsSellerOrderReceivableAmountCountOutput = []*AnalyticsCountItem

type AnalyticsSellerOrderReceivableAmountInput struct {
	StoreId     uint    `json:"store_id"`
	StartAmount float64 `json:"start_amount" dc:"开始金额"`
	EndAmount   float64 `json:"end_time" dc:"结束金额"`
	PaginationInput
}

type AnalyticsSellerOrderReceivableAmountOutput = ml.Pagination[*AnalyticsSellerOrderInfoVo]

// AnalyticsSellerOrderReceivableBuyerCountInput 应收账款-按客户
type AnalyticsSellerOrderReceivableBuyerCountInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsSellerOrderReceivableBuyerCountOutput = []*AnalyticsSellerOrderInfoVo

type AnalyticsSellerOrderReceivableBuyerInput struct {
	StoreId      uint `json:"store_id"`
	BuyerStoreId uint `json:"buyer_store_id"`
	PaginationInput
}

type AnalyticsSellerOrderReceivableBuyerOutput = ml.Pagination[*AnalyticsSellerOrderInfoVo]

// AnalyticsSellerOrderTrendInput 订单额与实际收额曲线图
type AnalyticsSellerOrderTrendInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
}

type AnalyticsSellerOrderTrendItem struct {
	Time   string  `json:"time"`   // 时间
	Amount float64 `json:"amount"` // 订单额
}

type AnalyticsSellerOrderTrendOutput struct {
	Product []*AnalyticsSellerOrderTrendItem `json:"product"`
	Payment []*AnalyticsSellerOrderTrendItem `json:"payment"`
}

type AnalyticsSellerOrderStatInput struct {
	StoreId uint `json:"store_id"`
}

type AnalyticsSellerOrderStatOutput struct {
	Amount       float64 `json:"amount"`        // 应收账款
	WaitShipping int     `json:"wait_shipping"` // 待发货
	ActiveUser   int     `json:"active_user"`   // 活跃客户
	TradeUser    int     `json:"trade_user"`    // 交易记录客户
	StockWarn    int     `json:"stock_warn"`    // 库存告警
}

type SellerDashboardInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	TimeRangeType  string   `json:"time_range_type"`                   //day,week,month,year,range
	CustomerTagIds []uint64 `json:"customer_tag_ids"                 ` //客群标签
	Search         string   `json:"search"         v:"y_search"`       //客户信息搜索(支持客户名字、客户编码、客户联系人、联系电话)
	SalesmanIds    []uint   `json:"salesman_ids"                    `  //业务员
	GroupId        []uint   `json:"group_id"  `                        //商品分组
	ProductTagId   []uint   `json:"product_tag_id"`                    //商品标签
}

type SellerDashboardSkuInput struct {
	StoreId uint `json:"store_id"`
	TimeRange
	PaginationInput
	TimeRangeType  string   `json:"time_range_type"`                   //day,week,month,year,range
	CustomerTagIds []uint64 `json:"customer_tag_ids"                 ` //客群标签
	Search         string   `json:"search"         v:"y_search"`       //客户信息搜索(支持客户名字、客户编码、客户联系人、联系电话)
	SalesmanIds    []uint   `json:"salesman_ids"                    `  //业务员
}

type DashBoardTimeRangeInput struct {
	TimeRange
	TimeRangeType string `json:"time_range_type"` //day,week,month,year,range
}

type DashBoardCol = struct {
	key   string
	name  string
	value string
}

type DashboardRow = []*DashBoardCol

type AnalyticsSellerOrderDashboardOutput = []*DashboardRow

type DashboardTotalCustomerCol struct {
	BuyerStoreId             uint               `json:"buyer_store_id"`               //客户ID，即采购商ID
	Store                    *StoreBaseVo       `json:"store"`                        //采购商详细信息
	CustomerTags             []*entity.StoreTag `json:"customer_tags"`                //客群列表
	CurrentRangeAmount       float64            `json:"current_range_amount"`         //本期金额
	CurrentRangePercent      float64            `json:"current_range_percent"`        //本期占比
	PreviousRangeAmount      float64            `json:"previous_range_amount"`        //上期金额
	PreviousRangePercent     float64            `json:"previous_range_percent"`       //上期占比
	LastYearSameRangeAmount  float64            `json:"last_year_same_range_amount"`  //去年同期金额
	LastYearSameRangePercent float64            `json:"last_year_same_range_percent"` //去年同期占比
	YearOverYearGrowthRate   float64            `json:"year_over_year_growth_rate"`   //同比增长率
	SequentialGrowthRate     float64            `json:"sequential_growth_rate"`       //环比增长率
}

type DashboardTotalTagCol struct {
	CustomerTagId            uint             `json:"customer_tag_id"                   ` //客群编号
	CustomerTag              *entity.StoreTag `json:"customer_tag"`                       //客群详细
	CurrentRangeAmount       float64          `json:"current_range_amount"`               //本期金额
	CurrentRangePercent      float64          `json:"current_range_percent"`              //本期占比
	PreviousRangeAmount      float64          `json:"previous_range_amount"`              //上期金额
	PreviousRangePercent     float64          `json:"previous_range_percent"`             //上期占比
	LastYearSameRangeAmount  float64          `json:"last_year_same_range_amount"`        //去年同期金额
	LastYearSameRangePercent float64          `json:"last_year_same_range_percent"`       //去年同期占比
	YearOverYearGrowthRate   float64          `json:"year_over_year_growth_rate"`         //同比增长率
	SequentialGrowthRate     float64          `json:"sequential_growth_rate"`             //环比增长率
}

type DashboardTotalCustomerVo = DashboardTotalCustomerCol

type DashboardTotalCustomerTagCol struct {
	CustomerTagId            uint                        `json:"customer_tag_id"                   ` //客群编号
	CustomerTag              *entity.StoreTag            `json:"customer_tag"`                       //客群详细
	CustomerRows             []*DashboardTotalCustomerVo `json:"customer_rows"`                      //客户列表
	CurrentRangeAmount       float64                     `json:"current_range_amount"`               //本期金额
	CurrentRangePercent      float64                     `json:"current_range_percent"`              //本期占比
	PreviousRangeAmount      float64                     `json:"previous_range_amount"`              //上期金额
	PreviousRangePercent     float64                     `json:"previous_range_percent"`             //上期占比
	LastYearSameRangeAmount  float64                     `json:"last_year_same_range_amount"`        //去年同期金额
	LastYearSameRangePercent float64                     `json:"last_year_same_range_percent"`       //去年同期占比
	YearOverYearGrowthRate   float64                     `json:"year_over_year_growth_rate"`         //同比增长率
	SequentialGrowthRate     float64                     `json:"sequential_growth_rate"`             //环比增长率
}

type DashboardTotalSum struct {
	CurrentRangeAmount       float64 `json:"current_range_amount"`         //本期金额-合计
	CurrentRangePercent      float64 `json:"current_range_percent"`        //本期占比-合计
	PreviousRangeAmount      float64 `json:"previous_range_amount"`        //上期金额-合计
	PreviousRangePercent     float64 `json:"previous_range_percent"`       //上期占比-合计
	LastYearSameRangeAmount  float64 `json:"last_year_same_range_amount"`  //去年同期金额-合计
	LastYearSameRangePercent float64 `json:"last_year_same_range_percent"` //去年同期占比-合计
	YearOverYearGrowthRate   float64 `json:"year_over_year_growth_rate"`   //同比增长率-合计
	SequentialGrowthRate     float64 `json:"sequential_growth_rate"`       //环比增长率-合计
}

type SellerDashboardSalesAmountCustomerOutput struct {
	SalesAmountDashboard []*DashboardTotalCustomerCol `json:"sales_amount_dashboard"` //营业收入、营业流水
	SalesAmountSum       DashboardTotalSum            `json:"sales_amount_sum"`       //营业收入、营业流水-合计
}

type SellerDashboardCostAmountCustomerOutput struct {
	CostAmountDashboard []*DashboardTotalCustomerCol `json:"cost_amount_dashboard"` //营业成本
	CostAmountSum       DashboardTotalSum            `json:"cost_amount_sum"`       //营业成本-合计
}

type SellerDashboardProfitAmountCustomerOutput struct {
	ProfitAmountDashboard []*DashboardTotalCustomerCol `json:"profit_amount_dashboard"` //营业毛利
	ProfitAmountSum       DashboardTotalSum            `json:"profit_amount_sum"`       //营业毛利-合计
}

type DashboardSpuGroupCol struct {
	GroupId                  int64   `json:"group_id"`                     //商品分组ID
	GroupName                string  `json:"group_name"`                   //分类名称
	CurrentRangeAmount       float64 `json:"current_range_amount"`         //本期金额
	CurrentRangePercent      float64 `json:"current_range_percent"`        //本期占比
	PreviousRangeAmount      float64 `json:"previous_range_amount"`        //上期金额
	PreviousRangePercent     float64 `json:"previous_range_percent"`       //上期占比
	LastYearSameRangeAmount  float64 `json:"last_year_same_range_amount"`  //去年同期金额
	LastYearSameRangePercent float64 `json:"last_year_same_range_percent"` //去年同期占比
	YearOverYearGrowthRate   float64 `json:"year_over_year_growth_rate"`   //同比增长率
	SequentialGrowthRate     float64 `json:"sequential_growth_rate"`       //环比增长率
}

type DashboardSpuGroupTagCol struct {
	CustomerTagId            uint                    `json:"customer_tag_id"     `         //客群编号
	CustomerTag              *entity.StoreTag        `json:"customer_tag"`                 //客群详细
	GroupRows                []*DashboardSpuGroupCol `json:"group_rows"`                   //商品分组列表
	CurrentRangeAmount       float64                 `json:"current_range_amount"`         //本期金额
	CurrentRangePercent      float64                 `json:"current_range_percent"`        //本期占比
	PreviousRangeAmount      float64                 `json:"previous_range_amount"`        //上期金额
	PreviousRangePercent     float64                 `json:"previous_range_percent"`       //上期占比
	LastYearSameRangeAmount  float64                 `json:"last_year_same_range_amount"`  //去年同期金额
	LastYearSameRangePercent float64                 `json:"last_year_same_range_percent"` //去年同期占比
	YearOverYearGrowthRate   float64                 `json:"year_over_year_growth_rate"`   //同比增长率
	SequentialGrowthRate     float64                 `json:"sequential_growth_rate"`       //环比增长率
}

type SellerDashboardSalesAmountSpuGroupOutput struct {
	SalesAmountDashboard []*DashboardSpuGroupCol `json:"sales_amount_dashboard"` //营业收入、营业流水
	SalesAmountSum       DashboardTotalSum       `json:"sales_amount_sum"`       //营业收入、营业流水-合计
}

type SellerDashboardSalesAmountSpuGroupTagOutput struct {
	SalesAmountDashboard []*DashboardSpuGroupTagCol `json:"sales_amount_dashboard"` //营业收入、营业流水
	SalesAmountSum       DashboardTotalSum          `json:"sales_amount_sum"`       //营业收入、营业流水-合计
}

type SellerDashboardRealAmountCustomerOutput struct {
	RealAmountDashboard []*DashboardTotalCustomerCol `json:"real_amount_dashboard"` //营业实收
	RealAmountSum       DashboardTotalSum            `json:"real_amount_sum"`       //营业实收-合计
}

type SellerDashboardTotalCustomerOutput struct {
	SalesAmountDashboard  []*DashboardTotalCustomerCol `json:"sales_amount_dashboard"`  //营业收入、营业流水
	SalesAmountSum        DashboardTotalSum            `json:"sales_amount_sum"`        //营业收入、营业流水-合计
	CostAmountDashboard   []*DashboardTotalCustomerCol `json:"cost_amount_dashboard"`   //营业成本
	CostAmountSum         DashboardTotalSum            `json:"cost_amount_sum"`         //营业成本-合计
	ProfitAmountDashboard []*DashboardTotalCustomerCol `json:"profit_amount_dashboard"` //营业毛利
	ProfitAmountSum       DashboardTotalSum            `json:"profit_amount_sum"`       //营业毛利-合计
	RealAmountDashboard   []*DashboardTotalCustomerCol `json:"real_amount_dashboard"`   //营业实收
	RealAmountSum         DashboardTotalSum            `json:"real_amount_sum"`         //营业实收-合计
}

type SellerDashboardSalesAmountTagOutput struct {
	SalesAmountDashboard []*DashboardTotalTagCol `json:"sales_amount_dashboard"` //营业收入、营业流水
	SalesAmountSum       DashboardTotalSum       `json:"sales_amount_sum"`       //营业收入、营业流水-合计
}

type SellerDashboardCostAmountTagOutput struct {
	CostAmountDashboard []*DashboardTotalTagCol `json:"cost_amount_dashboard"` //营业成本
	CostAmountSum       DashboardTotalSum       `json:"cost_amount_sum"`       //营业成本-合计
}

type SellerDashboardProfitAmountTagOutput struct {
	ProfitAmountDashboard []*DashboardTotalTagCol `json:"profit_amount_dashboard"` //营业毛利
	ProfitAmountSum       DashboardTotalSum       `json:"profit_amount_sum"`       //营业毛利-合计
}

type SellerDashboardRealAmountTagOutput struct {
	RealAmountDashboard []*DashboardTotalTagCol `json:"real_amount_dashboard"` //营业实收
	RealAmountSum       DashboardTotalSum       `json:"real_amount_sum"`       //营业实收-合计
}

type SellerDashboardTotalTagOutput struct {
	SalesAmountDashboard  []*DashboardTotalTagCol `json:"sales_amount_dashboard"`  //营业收入、营业流水
	SalesAmountSum        DashboardTotalSum       `json:"sales_amount_sum"`        //营业收入、营业流水-合计
	CostAmountDashboard   []*DashboardTotalTagCol `json:"cost_amount_dashboard"`   //营业成本
	CostAmountSum         DashboardTotalSum       `json:"cost_amount_sum"`         //营业成本-合计
	ProfitAmountDashboard []*DashboardTotalTagCol `json:"profit_amount_dashboard"` //营业毛利
	ProfitAmountSum       DashboardTotalSum       `json:"profit_amount_sum"`       //营业毛利-合计
	RealAmountDashboard   []*DashboardTotalTagCol `json:"real_amount_dashboard"`   //营业实收
	RealAmountSum         DashboardTotalSum       `json:"real_amount_sum"`         //营业实收-合计
}

type SellerDashboardSalesAmountCustomerTagOutput struct {
	SalesAmountDashboard []*DashboardTotalCustomerTagCol `json:"sales_amount_dashboard"` //营业收入、营业流水
	SalesAmountSum       DashboardTotalSum               `json:"sales_amount_sum"`       //营业收入、营业流水-合计
}

type SellerDashboardRealAmountCustomerTagOutput struct {
	RealAmountDashboard []*DashboardTotalCustomerTagCol `json:"real_amount_dashboard"` //营业实收
	RealAmountSum       DashboardTotalSum               `json:"real_amount_sum"`       //营业实收-合计
}

type SellerDashboardTotalCustomerTagOutput struct {
	SalesAmountDashboard  []*DashboardTotalCustomerTagCol `json:"sales_amount_dashboard"`  //营业收入、营业流水
	SalesAmountSum        DashboardTotalSum               `json:"sales_amount_sum"`        //营业收入、营业流水-合计
	CostAmountDashboard   []*DashboardTotalCustomerTagCol `json:"cost_amount_dashboard"`   //营业成本
	CostAmountSum         DashboardTotalSum               `json:"cost_amount_sum"`         //营业成本-合计
	ProfitAmountDashboard []*DashboardTotalCustomerTagCol `json:"profit_amount_dashboard"` //营业毛利
	ProfitAmountSum       DashboardTotalSum               `json:"profit_amount_sum"`       //营业毛利-合计
	RealAmountDashboard   []*DashboardTotalCustomerTagCol `json:"real_amount_dashboard"`   //营业实收
	RealAmountSum         DashboardTotalSum               `json:"real_amount_sum"`         //营业实收-合计
}

type DashboardTimeRangeOutput struct {
	CurrentStartTime  *gtime.Time `json:"current_start_time" `   //当前统计周期，起始时间
	CurrentEndTime    *gtime.Time `json:"current_end_time" `     //当前统计周期，终止时间
	PreviousStartTime *gtime.Time `json:"previous_start_time" `  //上期统计周期，起始时间
	PreviousEndTime   *gtime.Time `json:"previous_end_time" `    //上期统计周期，终止时间
	LastYearStartTime *gtime.Time `json:"last_year_start_time" ` //去年同期，起始时间
	LastYearEndTime   *gtime.Time `json:"last_year_end_time" `   //去年同期，终止时间
}

type SellerOrderDashboardVo struct {
	StoreId      uint               `json:"store_id"`      //采购商ID
	Store        *StoreBaseVo       `json:"store"`         //采购商详细信息
	Amount       float64            `json:"amount"`        //金额
	Percent      float64            `json:"percent"`       //占比
	CustomerTags []*entity.StoreTag `json:"customer_tags"` //客群标签列表
}

type SellerDashboardTagVo struct {
	TagId       int64            `json:"tag_id"`       //客群ID
	CustomerTag *entity.StoreTag `json:"customer_tag"` //客群详细信息
	Amount      float64          `json:"amount"`       //金额
	Percent     float64          `json:"percent"`      //占比
}

type SellerDashboardCustomerTagVo struct {
	TagId        int64                     `json:"tag_id"`        //客群ID
	CustomerTag  *entity.StoreTag          `json:"customer_tag"`  //客群详细信息
	Amount       float64                   `json:"amount"`        //金额
	Percent      float64                   `json:"percent"`       //占比
	CustomerRows []*SellerOrderDashboardVo `json:"customer_rows"` //客户信息
}

type SellerDashboardTagOutput = []*SellerDashboardTagVo

type SellerOrderDashboardOutput = []*SellerOrderDashboardVo

type SellerDashboardCustomerTagOutput = []*SellerDashboardCustomerTagVo

// SellerDashboardSkuVo 商品Sku信息
type SellerDashboardSkuVo struct {
	ItemId               uint                      `json:"item_id" `               //商品SKU编号
	ProductItem          *entity.ProductItem       `json:"product_item"`           //商品SKU详细信息
	ItemSalesAmount      float64                   `json:"item_sales_amount"`      //商品销售金额
	ItemSalesPercent     float64                   `json:"item_sales_percent"`     //商品销售占比：该销售金额 除以 所有商品总金额
	ItemProfitAmount     float64                   `json:"item_profit_amount"`     //商品利润（毛利）
	ItemProfitPercent    float64                   `json:"item_profit_percent"`    //商品利润率（毛利率）：销售额 减去 成本，除以销售额
	Spec                 []*ISpecVo                `json:"spec"`                   //商品规格
	Unit                 []*BuyerProductItemUnitVo `json:"unit"`                   //商品单位
	SalesNum             float64                   `json:"sales_num"`              //商品销售数量
	SalesSequentialRate  float64                   `json:"sales_sequential_rate"`  //商品销售额环比
	ProfitSequentialRate float64                   `json:"profit_sequential_rate"` //商品毛利率环比
	SalesAveragePrice    float64                   `json:"sales_average_price"`    //销售均价
}

type SellerDashboardSkuList = []*SellerDashboardSkuVo

type SellerDashboardSkuOutput = ml.Pagination[*SellerDashboardSkuVo]

type SellerOrderDashboardSpuVo struct {
	ProductId uint64                 `json:"product_id"` //商品SPU编号
	Amount    float64                `json:"amount"`     //金额
	Groups    []*entity.ProductGroup `json:"groups"`     //商品所属分组（可能是任意级别的分类）
}

type SellerOrderDashboardSpuOutput = []*SellerOrderDashboardSpuVo

type SellerOrderDashboardSpuGroupVo struct {
	GroupId   int64   `json:"group_id"`   //商品SPU的一级分类编号
	GroupName string  `json:"group_name"` //分类名称
	Amount    float64 `json:"amount"`     //金额
	Percent   float64 `json:"percent"`    //占比
}

type SellerOrderDashboardSpuGroupOutput = []*SellerOrderDashboardSpuGroupVo

type ExportSalesAmountCustomerOutput struct {
}

type ExportRealAmountCustomerOutput struct {
}

type ExportSalesAmountTagOutput struct {
}

type ExportSalesAmountCustomerTagOutput struct {
}

type ExportRealAmountTagOutput struct {
}

type ExportSkuOutput struct {
}

type ExportRealAmountCustomerTagOutput struct {
}

type ExportTotalTagOutput struct {
}

type ExportSpuGroupOutput struct {
}

type ExportSpuGroupTagOutput struct {
}
