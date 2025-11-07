package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDistributionCommissionDao is internal type for wrapping internal DAO implements.
type internalDistributionCommissionDao = *internal.DistributionCommissionDao

// distributionCommissionDao is the data access object for table pay_distribution_commission.
// You can define custom methods on it to extend its functionality as you wish.
type distributionCommissionDao struct {
	internalDistributionCommissionDao
}

var (
	// DistributionCommission is globally public accessible object for table pay_distribution_commission operations.
	DistributionCommission = distributionCommissionDao{
		internal.NewDistributionCommissionDao(),
	}
)

// Fill with you ideas below.
