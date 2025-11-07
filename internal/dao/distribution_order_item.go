package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDistributionOrderItemDao is internal type for wrapping internal DAO implements.
type internalDistributionOrderItemDao = *internal.DistributionOrderItemDao

// distributionOrderItemDao is the data access object for table trade_distribution_order_item.
// You can define custom methods on it to extend its functionality as you wish.
type distributionOrderItemDao struct {
	internalDistributionOrderItemDao
}

var (
	// DistributionOrderItem is globally public accessible object for table trade_distribution_order_item operations.
	DistributionOrderItem = distributionOrderItemDao{
		internal.NewDistributionOrderItemDao(),
	}
)

// Fill with you ideas below.
