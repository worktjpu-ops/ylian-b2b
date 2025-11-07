package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalOrderReturnReasonDao is internal type for wrapping internal DAO implements.
type internalOrderReturnReasonDao = *internal.OrderReturnReasonDao

// orderReturnReasonDao is the data access object for table trade_order_return_reason.
// You can define custom methods on it to extend its functionality as you wish.
type orderReturnReasonDao struct {
	internalOrderReturnReasonDao
}

var (
	// OrderReturnReason is globally public accessible object for table trade_order_return_reason operations.
	OrderReturnReason = orderReturnReasonDao{
		internal.NewOrderReturnReasonDao(),
	}
)

// Fill with you ideas below.
