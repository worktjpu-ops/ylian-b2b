package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAnalyticsReturnDao is internal type for wrapping internal DAO implements.
type internalAnalyticsReturnDao = *internal.AnalyticsReturnDao

// analyticsReturnDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type analyticsReturnDao struct {
	internalAnalyticsReturnDao
}

var (
	// AnalyticsReturn is globally public accessible object for table trade_order_info operations.
	AnalyticsReturn = analyticsReturnDao{
		internal.NewAnalyticsReturnDao(),
	}
)

// Fill with you ideas below.
