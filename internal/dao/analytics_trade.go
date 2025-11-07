package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAnalyticsTradeDao is internal type for wrapping internal DAO implements.
type internalAnalyticsTradeDao = *internal.AnalyticsTradeDao

// AnalyticsTradeDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type AnalyticsTradeDao struct {
	internalAnalyticsTradeDao
}

var (
	// AnalyticsTrade is globally public accessible object for table trade_order_info operations.
	AnalyticsTrade = AnalyticsTradeDao{
		internal.NewAnalyticsTradeDao(),
	}
)

// Fill with you ideas below.
