package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserLoginHistoryDao is internal type for wrapping internal DAO implements.
type internalUserLoginHistoryDao = *internal.UserLoginHistoryDao

// userLoginHistoryDao is the data access object for table account_user_login_history.
// You can define custom methods on it to extend its functionality as you wish.
type userLoginHistoryDao struct {
	internalUserLoginHistoryDao
}

var (
	// UserLoginHistory is globally public accessible object for table account_user_login_history operations.
	UserLoginHistory = userLoginHistoryDao{
		internal.NewUserLoginHistoryDao(),
	}
)

// Fill with you ideas below.
