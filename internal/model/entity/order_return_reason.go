package entity

// OrderReturnReason is the golang structure for table order_return_reason.
type OrderReturnReason struct {
	ReturnReasonId   uint   `json:"return_reason_id"   ` // 售后编号
	ReturnReasonName string `json:"return_reason_name" ` // 售后理由
	ReturnReasonSort int    `json:"return_reason_sort" ` // 售后排序
}
