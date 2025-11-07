package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAnalyticsProductDao is internal type for wrapping internal DAO implements.
type internalAnalyticsProductDao = *internal.AnalyticsProductDao

// analyticsProductDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type analyticsProductDao struct {
	internalAnalyticsProductDao
}

var (
	// AnalyticsProduct is globally public accessible object for table trade_order_info operations.
	AnalyticsProduct = analyticsProductDao{
		internal.NewAnalyticsProductDao(),
	}
)

// Fill with you ideas below.
