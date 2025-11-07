package trade

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 新增订单
// ---------------------------------------------------------------------------------------------------------------------

// BuyerOrderCartItem 购物车商品
type BuyerOrderCartItem struct {
	ProductId    int64   `json:"product_id"    v:"required#请输入产品编号"`       // 产品编号
	ItemId       int64   `json:"item_id"       v:"required#请输入商品编号"`       // 商品编号
	UnitId       int64   `json:"unit_id"       v:"required#请输入单位编号"`       // 单位编号
	CartQuantity float64 `json:"cart_quantity" v:"required|min:1#请输入商品数量"` // 购买商品数量
}

// BuyerOrderAddReq 订单添加请求结构体
type BuyerOrderAddReq struct {
	g.Meta `path:"/trade/order/add" tags:"交易订单" method:"post" summary:"用户订单添加"  auth:"res:BuyerOrder:c"`

	CartItems      []*BuyerOrderCartItem `json:"cart_items"`                               // 下单商品数据:商品编号|数量,商品编号|数量...
	ActivityId     int64                 `json:"activity_id"`                              // 活动编号
	UdId           int64                 `json:"ud_id"             v:"required#请输入收货地址编号"` // 收货地址编号
	DeliveryTypeId int64                 `json:"delivery_type_id"  v:"required#请输入配送方式"`   // 配送方式
	PaymentTypeId  int64                 `json:"payment_type_id"   v:"required#请输入付款方式"`   // 付款方式
	OrderMessage   string                `json:"order_message"`                            // 消息
	InvoiceId      int64                 `json:"invoice_id"`                               // 发票
}

type BuyerOrderAddRes model.OrderAddOutput

// ---------------------------------------------------------------------------------------------------------------------
// 订单预览
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderPreviewReq struct {
	g.Meta `path:"/trade/order/preview" tags:"交易订单" method:"post" summary:"订单预览添加" auth:"res:BuyerOrder:c"`

	CartItems      []*BuyerOrderCartItem `json:"cart_items"`                               // 下单商品数据:商品编号|数量,商品编号|数量...
	ActivityId     int64                 `json:"activity_id"`                              // 活动编号
	UdId           int64                 `json:"ud_id"             v:"required#请输入收货地址编号"` // 收货地址编号
	DeliveryTypeId int64                 `json:"delivery_type_id"  v:"required#请输入配送方式"`   // 配送方式
	PaymentTypeId  int64                 `json:"payment_type_id"   v:"required#请输入付款方式"`   // 付款方式
	OrderMessage   string                `json:"order_message"`                            // 消息
	InvoiceId      int64                 `json:"invoice_id"`                               // 发票
}

type BuyerOrderPreviewRes model.OrderAddOutput

// ---------------------------------------------------------------------------------------------------------------------
// 订单列表
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderListReq struct {
	g.Meta `path:"/trade/order/list" tags:"交易订单" method:"get" summary:"用户订单列表" auth:"res:BuyerOrder:r"`

	model.PaginationInput
	Sort string `json:"sort"  d:"desc"               v:"in:desc,asc" dc:"排序条件" `
	Sidx string `json:"sidx"  d:"created_at"         v:"required|in:created_at"            dc:"排序字段" `
	model.TimeRange
	Search        string   `json:"search"         v:"y_search"` // 搜索
	OrderId       []string `json:"order_id"                   ` // 订单编号
	OrderStateId  []uint   `json:"order_state_id"             ` // 订单状态(LIST):2011-待订单审核;2013-待财务审核;2020-待配货/待出库审核;2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	ReturnStateId []uint   `json:"return_state_id"`             // 退货状态(LIST):3 未申请售后-10(默认); 售后申请等待商家处理-20; 售后成功-30; 售后关闭-40;
}

type BuyerOrderListRes struct {
	Items   interface{} `json:"items"    dc:"分页数据内容"`
	Page    int         `json:"page"`    // 分页号码
	Total   int         `json:"total"`   // 总页数
	Records int         `json:"records"` // 数据总数
	Size    int         `json:"size"`    // 单页数量
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单详情
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderDetailReq struct {
	g.Meta `path:"/trade/order/detail" tags:"交易订单" method:"get" summary:"订单详情接口" auth:"res:BuyerOrder:r"`

	OrderId string `json:"order_id" v:"required#请输入订单编号"   dc:"订单编号"`
}

type BuyerOrderDetailRes struct {
	model.BuyerOrderDetailVo
}

// ---------------------------------------------------------------------------------------------------------------------
// 订单取消
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderCancelReq struct {
	g.Meta `path:"/trade/order/cancel" tags:"交易订单" method:"post" summary:"订单取消接口" auth:"res:BuyerOrderCancel:c"`

	OrderId           []string `json:"order_id" v:"required#请输入订单编号"   dc:"订单编号"`
	OrderCancelReason string   `json:"order_cancel_reason"  dc:"取消原因"`
}

type BuyerOrderCancelRes struct {
	OrderId []string          `json:"order_id"  dc:"订单编号"`
	Err     map[string]string `json:"err"       dc:"订单失败原因"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 收货
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderReceiveItem struct {
	ProductId uint64 `json:"product_id"  v:"required#请输入订单编号" dc:"商品编号"`
	ItemId    uint64 `json:"item_id"     v:"required#请输入商品编号" dc:"订单商品编号"`
	//UnitId    uint64 `json:"unit_id"     v:"required#请输入单位编号" dc:"订单单位编号"`
}

type BuyerOrderReceive struct {
	OrderId string                  `json:"order_id" v:"required" dc:"订单编号"`
	Items   []BuyerOrderReceiveItem `json:"items"    v:"required" dc:"商品编号"`
}

type BuyerOrderReceiveReq struct {
	g.Meta `path:"/trade/order/receive" tags:"交易订单" method:"post" summary:"订单确认收货接口" auth:"res:BuyerOrderReceive:c"`

	OrderIds           []BuyerOrderReceive `json:"order_ids" v:"required#请输入订单编号"   dc:"订单编号"`
	OrderFinanceReason string              `json:"order_finance_reason"  dc:"原因"`
}
type BuyerOrderReceiveRes struct {
	OrderId []string          `json:"order_id"  v:"required#请输入订单编号"  dc:"订单编号"`
	Err     map[string]string `json:"err"       dc:"订单失败原因"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 批量增加评价
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderCommentItem struct {
	CommentId      uint64 `json:"comment_id"           dc:"评价编号"`
	ProductId      uint64 `json:"product_id"  v:"required#请输入产品编号" dc:"商品编号"`
	ItemId         uint64 `json:"item_id"     v:"required#请输入商品编号" dc:"订单商品编号"`
	CommentTag     []int  `json:"comment_tag" dc:"评价标签"`
	CommentContent string `json:"comment_content" dc:"评价内容"`
}

type BuyerOrderComment struct {
	OrderId string                  `json:"order_id" v:"required#请输入订单编号" dc:"订单编号"`
	Items   []BuyerOrderCommentItem `json:"items"    v:"required" dc:"商品编号"`
}

type BuyerOrderCommentReq struct {
	g.Meta `path:"/trade/order/comment" tags:"交易订单" method:"post" summary:"订单评价接口" auth:"res:BuyerComment:c"`

	OrderIds []BuyerOrderComment `json:"order_ids" v:"required#请输入订单编号"   dc:"订单编号"`
}
type BuyerOrderCommentRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 地图轨迹查
// ---------------------------------------------------------------------------------------------------------------------

type BuyerLogisticsTrackReq struct {
	g.Meta `path:"/trade/logistics/track" tags:"交易订单" method:"get" summary:"地图轨迹查询接口" auth:"res:BuyerOrder:r"`

	LogisticId string `json:"logistic_id"          v:"required#请输入出货单编号"` // 出货单编号
}
type BuyerLogisticsTrackRes model.LogisticsTrackOutput

// ---------------------------------------------------------------------------------------------------------------------
// 订单数量
// ---------------------------------------------------------------------------------------------------------------------

type BuyerOrderNumReq struct {
	g.Meta `path:"/trade/order/getOrderNum" tags:"交易订单" method:"get" summary:"用户中心订单数量" auth:"res:BuyerOrder:r"`
}

type BuyerOrderNumRes model.OrderNumOutput

type BuyerAccountsPayableReq struct {
	g.Meta `path:"/trade/order/accountsPayable" tags:"交易订单" method:"get" summary:"应还账款" auth:"res:BuyerOrder:r"`
	model.PaginationInput
}

type BuyerAccountsPayableRes model.BuyerAccountsPayableListOutput
