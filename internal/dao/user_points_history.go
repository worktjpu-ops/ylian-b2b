package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserPointsHistoryDao is internal type for wrapping internal DAO implements.
type internalUserPointsHistoryDao = *internal.UserPointsHistoryDao

// userPointsHistoryDao is the data access object for table pay_user_points_history.
// You can define custom methods on it to extend its functionality as you wish.
type userPointsHistoryDao struct {
	internalUserPointsHistoryDao
}

var (
	// UserPointsHistory is globally public accessible object for table pay_user_points_history operations.
	UserPointsHistory = userPointsHistoryDao{
		internal.NewUserPointsHistoryDao(),
	}
)

// Fill with you ideas below.
