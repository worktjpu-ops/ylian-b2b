package consts

import "yinglianai.com/internal/model"

// OrderStateId订单状态
const (
	ORDER_STATE_WAIT_PAY            uint = 2010 // 待付款 - 虚拟映射
	ORDER_STATE_WAIT_PAID           uint = 2016 // 已经付款 - 虚拟映射
	ORDER_STATE_WAIT_REVIEW         uint = 2011 // 待订单审核
	ORDER_STATE_WAIT_FINANCE_REVIEW uint = 2013 // 待财务审核
	ORDER_STATE_PICKING             uint = 2020 // 待配货
	ORDER_STATE_WAIT_SHIPPING       uint = 2030 // 待发货
	ORDER_STATE_SHIPPED             uint = 2040 // 已发货
	ORDER_STATE_RECEIVED            uint = 2050 // 已签收
	ORDER_STATE_FINISH              uint = 2060 // 已完成
	ORDER_STATE_CANCEL              uint = 2070 // 已取消
	ORDER_STATE_SELF_PICKUP         uint = 2080 // 自提 - 虚拟映射     交易关闭	         交易关闭
)

var OrderStateMap = map[uint]string{
	ORDER_STATE_WAIT_PAY:            "待付款",
	ORDER_STATE_WAIT_PAID:           "已经付款",
	ORDER_STATE_WAIT_REVIEW:         "待订单审核",
	ORDER_STATE_WAIT_FINANCE_REVIEW: "待财务审核",
	ORDER_STATE_PICKING:             "待出库",
	ORDER_STATE_WAIT_SHIPPING:       "待发货",
	ORDER_STATE_SHIPPED:             "已发货",
	ORDER_STATE_RECEIVED:            "已签收",
	ORDER_STATE_FINISH:              "已完成",
	ORDER_STATE_CANCEL:              "已关闭",
	ORDER_STATE_SELF_PICKUP:         "自提",
}

// ---------------------------------------------------------------------------------------------------------------------
// 退款
// "trade_order_base"."return_state_id" IS '售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）';
// ---------------------------------------------------------------------------------------------------------------------
const (
	ReturnStateDefault  model.OrderReturnStateEnum = 10 // 未申请售后-10(默认)
	ReturnStateApplying model.OrderReturnStateEnum = 20 // 售后申请等待商家处理-20
	ReturnStateSuccess  model.OrderReturnStateEnum = 30 // 售后成功-30
	ReturnStateClose    model.OrderReturnStateEnum = 40 // 售后关闭-40
)

// order_is_out 出库状态(ENUM):3020-未出库;3021-部分出库通过拆单解决这种问题;3022-已出库
const (
	ORDER_PICKING_STATE_NO   uint = 3020 //未出库
	ORDER_PICKING_STATE_PART uint = 3021 //部分出库通过拆单解决这种问题
	ORDER_PICKING_STATE_YES  uint = 3022 //已出库
)

// OrderIsShipped          发货状态(ENUM):3030-未发货;3032-已发货;3031-部分发货
const (
	ORDER_SHIPPED_STATE_NO   uint = 3030 //未发货
	ORDER_SHIPPED_STATE_PART uint = 3031 //部分发货
	ORDER_SHIPPED_STATE_YES  uint = 3032 //已发货

)

// OrderIsPaid 订单支付状态
const (
	ORDER_PAID_STATE_NO             uint = 3010 //未付款
	ORDER_PAID_STATE_FINANCE_REVIEW uint = 3011 //待付款审核
	ORDER_PAID_STATE_PART           uint = 3012 //部分付款
	ORDER_PAID_STATE_YES            uint = 3013 //已付款

)

// OrderCreditRepayStatus 订单赊账还款状态
const (
	ORDER_CREDIT_REPAY_STATUS_NO   uint = 10 //不需要还款
	ORDER_CREDIT_REPAY_STATUS_NEED uint = 20 //需要还款
	ORDER_CREDIT_REPAY_STATUS_PAID uint = 30 //已经还款
)

// OrderIsReceived     收货状态(ENUM):3040-未收货;3041-部分收货;3042-已收货
const (
	ORDER_RECEIVE_STATE_NO   uint = 3040 //未收货
	ORDER_RECEIVE_STATE_PART uint = 3041 //部分收货
	ORDER_RECEIVE_STATE_YES  uint = 3042 //已收货

)

// BillTypeId           出入库单据业务类别purchase_type_id, sale_type_id(ENUM):2750-入库;2700-出库;2855-采购订单;2850-销售订单
const (
	BillTypeOut model.BillTypeEnum = 2700 //出库单
	BillTypeIn  model.BillTypeEnum = 2750 //入库单
	BillTypeSo  model.BillTypeEnum = 2850 //销售订单
	BillTypePo  model.BillTypeEnum = 2855 //采购订单
)

// TransportTypeId  库存类型(ENUM)
const (
	StockInPurchase   model.TransportTypeEnum = 2701 //采购入库
	StockInReturn     model.TransportTypeEnum = 2702 //退货入库
	StockInAllocate   model.TransportTypeEnum = 2703 //调库入库
	StockInInventoryP model.TransportTypeEnum = 2704 //盘盈入库
	StockInInit       model.TransportTypeEnum = 2705 //期初入库
	StockInOther      model.TransportTypeEnum = 2706 //手工入库
	StockOutSale      model.TransportTypeEnum = 2751 //销售出库
	StockOutDamaged   model.TransportTypeEnum = 2752 //损坏出库
	StockOutAllocate  model.TransportTypeEnum = 2753 //调库出库
	StockOutLosses    model.TransportTypeEnum = 2754 //盘亏出库
	StockOutOther     model.TransportTypeEnum = 2755 //手工出库
	StockOutPoReturn  model.TransportTypeEnum = 2756 //采购退货出库

	StockOutAll model.TransportTypeEnum = 2700 //出库单
	StockInAll  model.TransportTypeEnum = 2750 //入库单
)

// StockState          状态: 10-待审核;20-已审核；30-已删除；40-作废
const (
	StockStateValid   model.StockStateEnum = 10 //待审核
	StockStateReview  model.StockStateEnum = 20 //已审核
	StockStateRemove  model.StockStateEnum = 30 //已删除
	StockStateInvalid model.StockStateEnum = 40 //作废
)

// StockTransferState
const (
	StockTransferStateValid     model.StockTransferStateEnum = 10 //待审核
	StockTransferStateOutReview model.StockTransferStateEnum = 20 //出已审核
	StockTransferStateInReview  model.StockTransferStateEnum = 30 //入已审核
	StockTransferStateRemove    model.StockTransferStateEnum = 40 //已删除
	StockTransferStateInvalid   model.StockTransferStateEnum = 50 //作废
	StockTransferStateFinish    model.StockTransferStateEnum = 60 //已完成
)

// StocktakingStatus '库存盘点单 审核状态：0-待审核，1-已审核，2-已作废'
const (
	StocktakingStatusNotReview model.StocktakingStatusEnum = 0 //待审核
	StocktakingStatusReviewed  model.StocktakingStatusEnum = 1 //已审核
	StocktakingStatusInvalid   model.StocktakingStatusEnum = 2 //已作废
)

// order_type 订单类型
const (
	OrderTypeBuyerCreate  model.OrderTypeEnum = 100 // 买家下单
	OrderTypeSellerCreate model.OrderTypeEnum = 200 // 供应商下单
)
const (
	ORDER_CANCEL_BY_BUYER  uint = 2201 //买家取消订单
	ORDER_CANCEL_BY_SELLER uint = 2202 //卖家取消订单
	ORDER_CANCEL_BY_ADMIN  uint = 2203 //平台取消

	//订单来源
	ORDER_FROM_PC     uint = 2301 //来源于pc端
	ORDER_FROM_WAP    uint = 2302 //来源于WAP手机端
	ORDER_FROM_WEBPOS uint = 2303 //来源于WEBPOS线下下单

	ORDER_STATE_ERROR  uint = 2090 //异常订单
	ORDER_STATE_RETURN uint = 2091 //退回订单 - 虚拟映射

	//骑手端
	ORDER_STATE_PICKUP         uint = 2045 //骑手取货
	ORDER_STATE_RIDER_RECEIVED uint = 2046 //骑手取货

	ORDER_CARDKIND_STATE_CARD    uint = 1001 //次卡类订单
	ORDER_CARDKIND_STATE_VOUCHER uint = 1002 //优惠券类订单
	ORDER_CARDKIND_STATE_COUPON  uint = 1003 //券码类订单

)

const (
	WithdrawApplicationStatusPending    = 10 // 等待处理，表示提现申请还未处理或确认。
	WithdrawApplicationStatusApproved   = 20 // 已批准
	WithdrawApplicationStatusRejected   = 30 // 被拒绝
	WithdrawApplicationStatusProcessing = 40 // 正在处理中
	WithdrawApplicationStatusCompleted  = 50 // 已完成
	WithdrawApplicationStatusFailed     = 60 // 失败
	WithdrawApplicationStatusCancelled  = 70 // 已取消
)

// AddressType string      地址类型：shipping 发货地址；return 退货地址
const (
	LogisticsAddressTypeShipping model.LAddressTypeEnum = "shipping"
	LogisticsAddressTypeReturn   model.LAddressTypeEnum = "return"
)

// ShippingType 发货类型：all 全部发货；part 部分发货
const (
	ShippingTypeAll  model.ShippingTypeEnum = "all"
	ShippingTypePart model.ShippingTypeEnum = "part"
)

// logistic_state '出货单状态：pending 待发货，shipped 已发货，cancel 废弃';
const (
	LogisticsStatePending model.LogisticStateEnum = "pending"
	LogisticsStateShipped model.LogisticStateEnum = "shipped"
	LogisticsStateCancel  model.LogisticStateEnum = "cancel"
)

// SupplyOrderState          状态: 10-待审核;20-已审核；30-已删除；40-作废
const (
	SupplyOrderStateValid   uint = 10 // 待审核
	SupplyOrderStateReview  uint = 20 // 已审核
	SupplyOrderStateRemove  uint = 30 // 已删除
	SupplyOrderStateInvalid uint = 40 // 作废
	SupplyOrderStateFinish  uint = 50 // 已完成
)

// WarehouseState 出入库状态(ENUM):10-未出（入）库;20-部分出（入）库3；30 -全部出（入）库
const (
	WarehouseStateNo   int = 10 // 未出入库
	WarehouseStatePart int = 20 // 部分出入库
	WarehouseStateYes  int = 30 // 已全部出入库
)

// deal_status
const (
	DealStatusProcess           uint = 1000 //交易状态：进行中
	DealStatusPendingSettlement uint = 2000 //交易状态：待结算
	DealStatusRefund            uint = 3000 //交易状态：退款
	DealStatusSuccess           uint = 4000 //交易状态：交易成功
	DealStatusClose             uint = 5000 //交易状态：交易关闭
	DealStatusOthers            uint = 9000 //交易状态：其它
)

// state         审核状态：100 待审核，200 已审核，300 不通过
// receive_state 收货状态：100 未收货，200 部分收货，300 已收货
// pay_state     退款状态：100 未退款，200 部分退款，300 已退款
// note_type     备注类型： b_note:订单买家留言，s_note:订单卖家备注，pr_note:退单备注
const (
	PickReturnPending  model.PkRnStateEnum = 100 // 待审核
	PickReturnReview   model.PkRnStateEnum = 200 // 已审核
	PickReturnRejected model.PkRnStateEnum = 300 // 不通过

	PickReturnReceiveNo   model.PkRnReceiveStateEnum = 100 // 未收货
	PickReturnReceivePart model.PkRnReceiveStateEnum = 200 // 部分收货
	PickReturnReceiveYes  model.PkRnReceiveStateEnum = 300 // 已收货

	PickReturnPayNo   model.PkRnPayStateEnum = 100 // 未退款
	PickReturnPayPart model.PkRnPayStateEnum = 200 // 部分退款
	PickReturnPayYes  model.PkRnPayStateEnum = 300 // 已退款

	NoteTypeOrderMsg    model.NoteTypeEnum = "b_note"  //买家留言
	NoteTypeOrderRemark model.NoteTypeEnum = "s_note"  //卖家备注
	NoteTypePickReturn  model.NoteTypeEnum = "pr_note" //退单备注
)

// PurchaseOrder
const (
	PurchaseOrder       int = 10 // 采购订单
	PurchaseOrderReturn int = 20 // 采购退单
)
