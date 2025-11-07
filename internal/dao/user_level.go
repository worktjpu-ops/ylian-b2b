package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserLevelDao is internal type for wrapping internal DAO implements.
type internalUserLevelDao = *internal.UserLevelDao

// userLevelDao is the data access object for table account_user_level.
// You can define custom methods on it to extend its functionality as you wish.
type userLevelDao struct {
	internalUserLevelDao
}

var (
	// UserLevel is globally public accessible object for table account_user_level operations.
	UserLevel = userLevelDao{
		internal.NewUserLevelDao(),
	}
)

// Fill with you ideas below.
