package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalOrderStateLogDao is internal type for wrapping internal DAO implements.
type internalOrderStateLogDao = *internal.OrderStateLogDao

// orderStateLogDao is the data access object for table trade_order_state_log.
// You can define custom methods on it to extend its functionality as you wish.
type orderStateLogDao struct {
	internalOrderStateLogDao
}

var (
	// OrderStateLog is globally public accessible object for table trade_order_state_log operations.
	OrderStateLog = orderStateLogDao{
		internal.NewOrderStateLogDao(),
	}
)

// Fill with you ideas below.
