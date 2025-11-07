package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDistributionOrderDao is internal type for wrapping internal DAO implements.
type internalDistributionOrderDao = *internal.DistributionOrderDao

// distributionOrderDao is the data access object for table trade_distribution_order.
// You can define custom methods on it to extend its functionality as you wish.
type distributionOrderDao struct {
	internalDistributionOrderDao
}

var (
	// DistributionOrder is globally public accessible object for table trade_distribution_order operations.
	DistributionOrder = distributionOrderDao{
		internal.NewDistributionOrderDao(),
	}
)

// Fill with you ideas below.
