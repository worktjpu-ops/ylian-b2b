package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAnalyticsSysDao is internal type for wrapping internal DAO implements.
type internalAnalyticsSysDao = *internal.AnalyticsSysDao

// analyticsSysDao is the data access object for table trade_order_info.
// You can define custom methods on it to extend its functionality as you wish.
type analyticsSysDao struct {
	internalAnalyticsSysDao
}

var (
	// AnalyticsSys is globally public accessible object for table trade_order_info operations.
	AnalyticsSys = analyticsSysDao{
		internal.NewAnalyticsSysDao(),
	}
)

// Fill with you ideas below.
