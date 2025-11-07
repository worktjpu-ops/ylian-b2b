package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserLoginDao is internal type for wrapping internal DAO implements.
type internalUserLoginDao = *internal.UserLoginDao

// userLoginDao is the data access object for table account_user_login.
// You can define custom methods on it to extend its functionality as you wish.
type userLoginDao struct {
	internalUserLoginDao
}

var (
	// UserLogin is globally public accessible object for table account_user_login operations.
	UserLogin = userLoginDao{
		internal.NewUserLoginDao(),
	}
)

// Fill with you ideas below.
