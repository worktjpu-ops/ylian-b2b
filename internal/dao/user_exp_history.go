package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserExpHistoryDao is internal type for wrapping internal DAO implements.
type internalUserExpHistoryDao = *internal.UserExpHistoryDao

// userExpHistoryDao is the data access object for table pay_user_exp_history.
// You can define custom methods on it to extend its functionality as you wish.
type userExpHistoryDao struct {
	internalUserExpHistoryDao
}

var (
	// UserExpHistory is globally public accessible object for table pay_user_exp_history operations.
	UserExpHistory = userExpHistoryDao{
		internal.NewUserExpHistoryDao(),
	}
)

// Fill with you ideas below.
