package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAnalyticsUserDao is internal type for wrapping internal DAO implements.
type internalAnalyticsUserDao = *internal.AnalyticsUserDao

// analyticsUserDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type analyticsUserDao struct {
	internalAnalyticsUserDao
}

var (
	// AnalyticsUser is globally public accessible object for table trade_order_info operations.
	AnalyticsUser = analyticsUserDao{
		internal.NewAnalyticsUserDao(),
	}
)

// Fill with you ideas below.
