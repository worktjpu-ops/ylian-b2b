package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserBaseDao is internal type for wrapping internal DAO implements.
type internalUserBaseDao = *internal.UserBaseDao

// userBaseDao is the data access object for table account_user_base.
// You can define custom methods on it to extend its functionality as you wish.
type userBaseDao struct {
	internalUserBaseDao
}

var (
	// UserBase is globally public accessible object for table account_user_base operations.
	UserBase = userBaseDao{
		internal.NewUserBaseDao(),
	}
)

// Fill with you ideas below.
