package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"
)

type BuyerOrderReturnListReq struct {
	g.Meta `path:"/trade/orderReturn/list" tags:"售后订单" method:"get" summary:"退单列表接口"  auth:"res:BuyerOrderReturn:r"`
	ml.BaseList

	ReturnId          string `json:"return_id" dc:"退单号"`                                                                                   // 退单号
	OrderId           string `json:"order_id" dc:"订单编号"`                                                                                   // 订单编号
	BuyerUserId       uint   `json:"buyer_user_id" dc:"买家编号"`                                                                              // 买家编号
	ReturnStateId     uint   `json:"return_state_id" dc:"卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-【客户】收款确认;3125-完成"` // 卖家处理状态
	ReturnChannelCode string `json:"return_channel_code" dc:"退款渠道(ENUM):money-余额;alipay-支付宝;wx_native-微信"`                                 // 退款渠道
	ReturnAddStart    uint64 `json:"return_add_start"  where:"GE"   dc:"退款完成时间-开始"`                                                        // 退款完成时间-开始
	ReturnAddEnd      uint64 `json:"return_add_end" where:"LE"    dc:"退款完成时间-结束"`
}

type BuyerOrderReturnListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

type BuyerOrderReturnDetailReq struct {
	g.Meta   `path:"/trade/orderReturn/get" tags:"售后订单" method:"get" summary:"退单详情接口" auth:"res:BuyerOrderReturn:r"`
	ReturnId string `json:"return_id"   v:"required#请输入退单编号"                  ` // 退单号
}

type BuyerOrderReturnDetailRes model.OrderReturnVo

type BuyerOrderReturnAllDetailReq struct {
	g.Meta `path:"/trade/orderReturn/allDetail" tags:"售后订单" method:"get" summary:"退单详情接口" auth:"res:BuyerOrderReturn:r"`
	model.PaginationInput
	OrderId string `json:"order_id"   v:"required#请输入订单编号"                  ` // 退单号
}

type BuyerOrderReturnAllDetailRes model.BuyerOrderReturnListOutput //OrderReturnItemVo

type BuyerOrderReturnEditReq struct {
	g.Meta `path:"/trade/orderReturn/edit" tags:"售后订单" method:"post" summary:"退单编辑接口" auth:"res:BuyerOrderReturn:u"`

	ReturnId string `json:"return_id"                     ` // 退单号
	OrderReturnAdd
}

type BuyerOrderReturnEditRes struct {
	ReturnId interface{} `json:"return_id"                     ` // 退单号
}

type BuyerOrderReturnCancelReq struct {
	g.Meta            `path:"/trade/orderReturn/cancel" tags:"售后订单" method:"post" summary:"退单取消接口" auth:"res:BuyerOrderReturn:d"`
	ReturnId          string `json:"return_id"   v:"required#请输入退单编号"                  ` // 退单号
	OrderCancelReason string `json:"order_cancel_reason"  dc:"取消原因"`
}

type BuyerOrderReturnCancelRes struct {
	OrderId []string `json:"return_id"  dc:"订单编号"`
}

type BuyerOrderReturnItemReq struct {
	g.Meta `path:"/trade/orderReturn/returnItem" tags:"售后订单" method:"post" summary:"退单新增接口" auth:"res:BuyerOrderReturn:r"`

	// 退单号
	OrderId     string `json:"order_id" dc:"订单编号"`
	OrderItemId string `json:"order_item_id" dc:"订单商品编号"`
}

type BuyerOrderReturnItemRes model.OrderReturnItemVo

type BuyerOrderReturnAddReq struct {
	g.Meta `path:"/trade/orderReturn/add" tags:"售后订单" method:"post" summary:"退单新增接口" auth:"res:BuyerOrderReturn:c"`

	ServiceTypeId      uint                            `json:"service_type_id"      dc:"售后服务类型(ENUM):1-退款;2-退货;3-换货;4-维修"` // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	OrderId            string                          `json:"order_id"             dc:"订单编号"`                             // 订单编号
	ReturnItems        []*model.OrderReturnItemInputVo `json:"return_items"         dc:"Items列表"`                          // 所选商品列表
	ReturnBuyerMessage string                          `json:"return_buyer_message" dc:"买家售后备注"`                           // 买家备注
	ReturnReasonId     uint                            `json:"return_reason_id"     dc:"售后理由编号"`                           // 售后理由编号
	ReturnAllFlag      bool                            `json:"return_all_flag"      dc:"售后标记(BOOL):true-全退， false-部分退"`    // 售后标记(BOOL):true-全退， false-部分退
	ReturnRefundAmount float64                         `json:"return_refund_amount" dc:"退款金额"`                             // 退款金额
	//ReturnCommissionFee float64                         `json:"return_commission_fee"`

	//OrderItemId        uint64  `json:"order_item_id"       dc:"订单商品表编号"`                        // 订单商品表编号
	//ReturnRefundAmount float64 `json:"return_refund_amount" dc:"退款金额"`                            // 退款金额
	//ReturnItemNum      uint    `json:"return_item_num"     dc:"退货商品数量"`                          // 退货商品数量
	//ReturnTel          string  `json:"return_tel"          dc:"联系电话"`                             // 联系电话
	//ReturnItemImage    string  `json:"return_item_image"   dc:"退款凭据(DOT)"`                        // 退款凭据(DOT)
}

type BuyerOrderReturnAddRes struct {
	ReturnId string `json:"return_id"                     ` // 退单号
}

type BuyerOrderReturnAddPreviewReq struct {
	g.Meta `path:"/trade/orderReturn/addPreview" tags:"售后订单预览" method:"post" summary:"退单新增预览接口" auth:"res:BuyerOrderReturn:c"`

	ServiceTypeId uint                            `json:"service_type_id"      dc:"售后服务类型(ENUM):1-退款;2-退货;3-换货;4-维修"` // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	OrderId       string                          `json:"order_id"             dc:"订单编号"`                             // 订单编号
	ReturnItems   []*model.OrderReturnItemInputVo `json:"return_items"         dc:"Items列表"`                          // 所选商品列表
	//ReturnBuyerMessage string                          `json:"return_buyer_message" dc:"买家售后备注"`                           // 买家备注
	//ReturnReasonId     uint                            `json:"return_reason_id"     dc:"售后理由编号"`                           // 售后理由编号
	ReturnAllFlag bool `json:"return_all_flag"      dc:"售后标记(BOOL):true-全退， false-部分退"` // 售后标记(BOOL):true-全退， false-部分退
	//ReturnRefundAmount float64                         `json:"return_refund_amount" dc:"退款金额"`                             // 退款金额
	//ReturnCommissionFee float64                         `json:"return_commission_fee"`

	//OrderItemId        uint64  `json:"order_item_id"       dc:"订单商品表编号"`                        // 订单商品表编号
	//ReturnRefundAmount float64 `json:"return_refund_amount" dc:"退款金额"`                            // 退款金额
	//ReturnItemNum      uint    `json:"return_item_num"     dc:"退货商品数量"`                          // 退货商品数量
	//ReturnTel          string  `json:"return_tel"          dc:"联系电话"`                             // 联系电话
	//ReturnItemImage    string  `json:"return_item_image"   dc:"退款凭据(DOT)"`                        // 退款凭据(DOT)
}

type BuyerOrderReturnAddPreviewRes struct {
	ServiceTypeId uint                            `json:"service_type_id"      dc:"售后服务类型(ENUM):1-退款;2-退货;3-换货;4-维修"` // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	OrderId       string                          `json:"order_id"             dc:"订单编号"`                             // 订单编号
	ReturnItems   []*model.OrderReturnItemInputVo `json:"return_items"         dc:"Items列表"`                          // 所选商品列表
	//ReturnBuyerMessage string                          `json:"return_buyer_message" dc:"买家售后备注"`                           // 买家备注
	//ReturnReasonId     uint                            `json:"return_reason_id"     dc:"售后理由编号"`                           // 售后理由编号
	ReturnAllFlag      bool    `json:"return_all_flag"      dc:"售后标记(BOOL):true-全退， false-部分退"` // 售后标记(BOOL):true-全退， false-部分退
	ReturnRefundAmount float64 `json:"return_refund_amount" dc:"退款金额"`                          // 退款金额
}
