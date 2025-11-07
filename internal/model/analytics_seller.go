package model

// ---------------------------------------------------------------------------------------------------------------------
// 订单状态统计
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderStateStatInput struct {
	StatScope []string
	StoreId   uint
}
type SellerOrderStateStat struct {
	WaitPay           int64 `json:"wait_pay"`
	WaitReview        int64 `json:"wait_review"`
	WaitFinanceReview int64 `json:"wait_finance_review"`
	Picking           int64 `json:"picking"`
	WaitShipping      int64 `json:"wait_shipping"`
	Shipped           int64 `json:"shipped"`
	Finish            int64 `json:"finish"`
	Cancel            int64 `json:"cancel"`

	ShippingWillExpired int64 `json:"shipping_will_expired"`
	ShippingExpired     int64 `json:"shipping_expired"`

	// trade_order_base '售后状态（未申请售后-10; 售后申请等待商家处理-20;  售后成功-30; 售后关闭-40;）';
	ReturnApply   int64 `json:"return_apply"`
	ReturnSuccess int64 `json:"return_success"`
	ReturnClose   int64 `json:"return_close"`
}
