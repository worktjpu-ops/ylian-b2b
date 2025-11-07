// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// StoreSetup is the golang structure for table store_setup.
type StoreSetup struct {
	StoreId             uint   `json:"store_id"               orm:"store_id"               ` // 店铺编号
	IsEnableAudit       bool   `json:"is_enable_audit"        orm:"is_enable_audit"        ` // 是否开启审核功能
	OrderProcess        string `json:"order_process"          orm:"order_process"          ` // 订单流程
	ReturnProcess       string `json:"return_process"         orm:"return_process"         ` // 退货流程
	OrderFullPayAudit   bool   `json:"order_full_pay_audit"   orm:"order_full_pay_audit"   ` // 订单支付全款时自动审核通过
	OrderFullPayFinance bool   `json:"order_full_pay_finance" orm:"order_full_pay_finance" ` // 订单支付全款时自动审核通过
	SplitOrder          bool   `json:"split_order"            orm:"split_order"            ` // 是否自动拆单
	ShippedExpired      int    `json:"shipped_expired"        orm:"shipped_expired"        ` // 订单发货超时
	ShippedWillExpired  int    `json:"shipped_will_expired"   orm:"shipped_will_expired"   ` // 订单发货即将超时
	FriendApplyAudit    bool   `json:"friend_apply_audit"     orm:"friend_apply_audit"     ` // 好友申请自动通过
	IsWts               bool   `json:"is_wts"                 orm:"is_wts"                 ` // 是否开启wts

	OrderProcessVo  []uint `json:"order_process_vo"          orm:"-"          ` // 订单流程
	ReturnProcessVo []uint `json:"return_process_vo"         orm:"-"         `  // 退货流程
}
