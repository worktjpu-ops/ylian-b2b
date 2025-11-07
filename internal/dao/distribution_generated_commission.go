package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDistributionGeneratedCommissionDao is internal type for wrapping internal DAO implements.
type internalDistributionGeneratedCommissionDao = *internal.DistributionGeneratedCommissionDao

// distributionGeneratedCommissionDao is the data access object for table trade_distribution_generated_commission.
// You can define custom methods on it to extend its functionality as you wish.
type distributionGeneratedCommissionDao struct {
	internalDistributionGeneratedCommissionDao
}

var (
	// DistributionGeneratedCommission is globally public accessible object for table trade_distribution_generated_commission operations.
	DistributionGeneratedCommission = distributionGeneratedCommissionDao{
		internal.NewDistributionGeneratedCommissionDao(),
	}
)

// Fill with you ideas below.
