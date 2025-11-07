package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserDistributionDao is internal type for wrapping internal DAO implements.
type internalUserDistributionDao = *internal.UserDistributionDao

// userDistributionDao is the data access object for table account_user_distribution.
// You can define custom methods on it to extend its functionality as you wish.
type userDistributionDao struct {
	internalUserDistributionDao
}

var (
	// UserDistribution is globally public accessible object for table account_user_distribution operations.
	UserDistribution = userDistributionDao{
		internal.NewUserDistributionDao(),
	}
)

// Fill with you ideas below.
