package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAnalyticsOrderDao is internal type for wrapping internal DAO implements.
type internalAnalyticsOrderDao = *internal.AnalyticsOrderDao

// analyticsOrderDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type analyticsOrderDao struct {
	internalAnalyticsOrderDao
}

var (
	// AnalyticsOrder is globally public accessible object for table trade_order_info operations.
	AnalyticsOrder = analyticsOrderDao{
		internal.NewAnalyticsOrderDao(),
	}
)

// Fill with you ideas below.
