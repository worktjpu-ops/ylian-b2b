package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

// ---------------------------------------------------------------------------------------------------------------------
// 新增订单
// ---------------------------------------------------------------------------------------------------------------------

// SellerOrderCartItem 购物车商品
type SellerOrderCartItem struct {
	ProductId          int64   `json:"product_id"    v:"required#请输入产品编号"`        // 产品编号
	ItemId             int64   `json:"item_id"       v:"required#请输入商品编号"`        // 商品编号
	UnitId             int64   `json:"unit_id"       v:"required#请输入单位编号"`        // 单位编号
	CartQuantity       float64 `json:"cart_quantity" v:"required|min:1#请输入商品数量"`  // 购买商品数量
	SellerSpecifyPrice float64 `json:"seller_specify_price" v:"required#请输入商品价格"` // 购买商品价格，用于供应商下单
}

type SellerOrderAddParams struct {
	CartItems []*SellerOrderCartItem `json:"cart_items" v:"required#请输入产品"` // 下单商品数据:商品编号|数量,商品编号|数量...
	//ActivityId     int64                  `json:"activity_id"`                              // 活动编号
	//PaymentTypeId  int64                  `json:"payment_type_id"`                          // 付款方式
	UdId              int64       `json:"ud_id"             `                     // 收货地址编号
	PaymentTypeId     int64       `json:"payment_type_id"   v:"required#请输入付款方式"` // 付款方式
	DeliveryTypeId    int64       `json:"delivery_type_id"  v:"required#请输入配送方式"` // 配送方式
	DeliveryTime      *gtime.Time `json:"delivery_time"`                          // 交货时间
	WarehouseId       uint64      `json:"warehouse_id"      `                     // 仓库
	BuyerStoreId      uint        `json:"buyer_store_id"    v:"required#请输入客户编号"` // 客户
	EmployeeId        uint        `json:"employee_id"       `                     // 业务员
	Remark            string      `json:"remark"`                                 // 备注
	Freight           float64     `json:"freight"`                                // 运费
	IsNeedCustomerPay bool        `json:"is_need_customer_pay"`
}

type SellerOrderAddReq struct {
	g.Meta `path:"/trade/order/add" tags:"交易订单" method:"post" summary:"供应商订单添加"  auth:"res:SellerOrder:c"`

	SellerOrderAddParams
}

type SellerOrderEditReq struct {
	g.Meta `path:"/trade/order/edit" tags:"交易订单" method:"post" summary:"供应商订单编辑"  auth:"res:SellerOrder:u"`

	SellerOrderAddParams
	OrderId string `json:"order_id" v:"required#请输入订单编号"`
}

type SellerOrderAddRes model.OrderAddOutput

// ---------------------------------------------------------------------------------------------------------------------
// 订单列表
// ---------------------------------------------------------------------------------------------------------------------

type OrderQueryParams struct {
	model.PaginationInput
	Sort string `json:"sort"  d:"desc"        v:"in:desc,asc"                       dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"  v:"required|in:created_at,review_at,finance_review_at,unpaid_duration,unshipped_duration"            dc:"排序字段" `
	model.TimeRange

	Search                string `json:"search"                     v:"y_search"` // 搜索
	SearchBuyerStore      string `json:"search_buyer_store"         v:"y_search"` // 搜索客户
	SearchBNote           string `json:"search_b_note"              v:"y_search"` // 搜索留言
	SearchSNote           string `json:"search_s_note"              v:"y_search"` // 搜索备注
	SearchExpressNum      string `json:"search_express_num"         v:"y_search"` // 搜索出货单
	SearchDeliveryAddress string `json:"search_delivery_address"    v:"y_search"` // 收货地址
	SearchSku             string `json:"search_sku"                 v:"y_search"` // 商品信息
	SaleManId             []uint `json:"sale_man_id"                            ` // 业务员
	OrderCreatorId        []uint `json:"order_creator_id"                       ` // 制单人

	OrderId         []string            `json:"order_id"`       // 订单编号
	OrderStateId    []uint              `json:"order_state_id"` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	ReturnStateId   []uint              `json:"return_state_id"`
	DeliveryTypeId  []uint              `json:"delivery_type_id"`
	OrderIsOut      []uint              `json:"order_is_out"`     // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	OrderIsShipped  []uint              `json:"order_is_shipped"` // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	WhIsOut         uint                `json:"wh_is_out"`        // 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
	WhIsShipped     uint                `json:"wh_is_shipped"`    // 发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
	PaymentTypeId   []uint              `json:"payment_type_id"`  // 支付方式(ENUM): 1301-货到付款; 1302-在线支付; 1303-白条支付; 1304-现金支付; 1305-线下支付;
	WareHouseId     []uint              `json:"ware_house_id"`
	ShipWareHouseId []uint              `json:"ship_ware_house_id"`
	OrderType       model.OrderTypeEnum `json:"order_type"`

	IsBNote uint `json:"is_b_note"  d:"0"  v:"in:0,1,2" dc:"是否留言" `
	IsSNote uint `json:"is_s_note"  d:"0"  v:"in:0,1,2" dc:"是否备注" `

	Tag string `json:"tag"                        v:"in:ShippingWillExpired,ShippingExpired"`
}
type SellerOrderListReq struct {
	g.Meta `path:"/trade/order/list" tags:"交易订单" method:"get" summary:"订单列表接口" auth:"res:SellerOrder:r"`

	OrderQueryParams
}

type SellerOrderListRes model.SellerOrderListOutput

// ---------------------------------------------------------------------------------------------------------------------
// 订单详情
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderDetailReq struct {
	g.Meta `path:"/trade/order/detail" tags:"交易订单" method:"get" summary:"订单详情接口" auth:"res:SellerOrder:r"`

	OrderId            string   `json:"order_id"    v:"required#请输入订单编号"   dc:"订单编号"`
	IsShowBuyerInfo    bool     `json:"is_show_buyer_info"`    // 是否展示客户详情，打印
	IsShowItemNumber   bool     `json:"is_show_item_number"`   // 是否展示商品编号，打印
	SelectOrderItemIds []uint64 `json:"select_order_item_ids"` // 打印选择商品编号
}

type SellerOrderDetailRes model.SellerOrderDetailVo

// ---------------------------------------------------------------------------------------------------------------------
// 订单详情sku列表接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderDetailSkuReq struct {
	g.Meta `path:"/trade/order/detail/sku" tags:"交易订单" method:"get" summary:"订单详情sku列表接口" auth:"res:SellerOrder:r"`

	OrderId     string `json:"order_id"    v:"required#请输入订单编号"   dc:"订单编号"`
	WarehouseId []uint `json:"warehouse_id"` // 仓库编号
}

type SellerOrderDetailSkuRes []*model.SellerOrderDetailItemVo

// ---------------------------------------------------------------------------------------------------------------------
// 订单取消
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderCancelReq struct {
	g.Meta `path:"/trade/order/cancel" tags:"交易订单" method:"post" summary:"订单取消接口" auth:"res:SellerOrderCancel:c"`

	OrderId           []string `json:"order_id"             v:"required#请输入订单编号"   dc:"订单编号"`
	OrderCancelReason string   `json:"order_cancel_reason"  v:"y_remark"`
}

type SellerOrderCancelRes struct {
	OrderId []string          `json:"order_id"  dc:"订单编号"`
	Err     map[string]string `json:"err"       dc:"订单失败原因"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 审核
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderReviewReq struct {
	g.Meta `path:"/trade/order/review" tags:"交易订单" method:"post" summary:"订单审核接口" auth:"res:SellerOrderReview:c"`

	OrderId           []string `json:"order_id"                 v:"required#请输入订单编号"   dc:"订单编号"`
	OrderReviewReason string   `json:"order_review_reason"      v:"y_remark"`
}

type SellerOrderReviewRes struct {
	OrderId []string          `json:"order_id"  dc:"订单编号"`
	Err     map[string]string `json:"err"       dc:"订单失败原因"`
}

type SellerOrderFinanceReq struct {
	g.Meta `path:"/trade/order/finance" tags:"交易订单" method:"post" summary:"订单财务审核接口" auth:"res:SellerOrderReview:c"`

	OrderId            []string `json:"order_id"              v:"required#请输入订单编号"   dc:"订单编号"`
	OrderFinanceReason string   `json:"order_finance_reason"  v:"y_remark"`
}

type SellerOrderFinanceRes struct {
	OrderId []string          `json:"order_id"  dc:"订单编号"`
	Err     map[string]string `json:"err"       dc:"订单失败原因"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 出库
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderPickingReq struct {
	g.Meta `path:"/trade/order/picking" tags:"交易订单" method:"post" summary:"订单出库审核接口" auth:"res:SellerOrderShipping:c"`

	OrderId       string               `json:"order_id"       v:"required#请输入订单编号"    dc:"订单编号"`
	Items         []*model.PickingItem `json:"items"          v:"required#请输入出库商品"    dc:"出库商品信息"` // 出库商品信息
	WarehouseId   uint                 `json:"warehouse_id"   v:"required#请输入仓库编号"    dc:"仓库编号"`   // 仓库编号
	BillRemark    string               `json:"bill_remark"    v:"y_remark"`                        // 单据备注
	StockBillDate *gtime.Time          `json:"stock_bill_date"       `                             // 单据日期
}

type SellerOrderPickingRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 发货
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderShippingReq struct {
	g.Meta `path:"/trade/order/shipping" tags:"交易订单" method:"post" summary:"订单发货审核接口" auth:"res:SellerOrderShipping:c"`

	model.OrderShippingInput
}

type SellerOrderShippingRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 收货
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderReceiveReq struct {
	g.Meta `path:"/trade/order/receive" tags:"交易订单" method:"post" summary:"订单确认收货接口"`

	OrderId            []string `json:"order_id"              v:"required#请输入订单编号"   dc:"订单编号"`
	OrderFinanceReason string   `json:"order_finance_reason"  v:"y_remark"`
}

type SellerOrderReceiveRes struct {
	OrderId []string          `json:"order_id"  dc:"订单编号"`
	Err     map[string]string `json:"err"       dc:"订单失败原因"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 状态退回
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderStateReBackReq struct {
	g.Meta `path:"/trade/order/reback" tags:"交易订单" method:"post" summary:"订单确认收货接口"  auth:"res:SellerOrder:u"`

	OrderId      string `json:"order_id"     v:"required#请输入订单编号"` // 订单编号
	Reason       string `json:"reason"       v:"y_remark"`
	OrderStateId uint   `json:"order_state_id"`
}

type SellerOrderStateReBackRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 日志
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderStateLogListReq struct {
	g.Meta `path:"/trade/order/listStateLog" tags:"交易订单" method:"get" summary:"订单日志列表接口"`
	ml.BaseList

	OrderId string `json:"order_id"  v:"required#请输入订单编号"   ` // 订单编号
}

type SellerOrderStateLogListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type SellerEditOrderStateLogReq struct {
	g.Meta `path:"/trade/order/stateLog" tags:"交易订单" method:"post" summary:"修改订单日志接口"  auth:"res:SellerOrder:u"`

	OrderStateLogId uint   `json:"order_state_log_id"  ` // 状态编号
	OrderStateNote  string `json:"order_state_note"    ` // 操作备注
}

type SellerEditOrderStateLogRes struct{}
