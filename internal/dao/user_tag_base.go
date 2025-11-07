package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserTagBaseDao is internal type for wrapping internal DAO implements.
type internalUserTagBaseDao = *internal.UserTagBaseDao

// userTagBaseDao is the data access object for table account_user_tag_base.
// You can define custom methods on it to extend its functionality as you wish.
type userTagBaseDao struct {
	internalUserTagBaseDao
}

var (
	// UserTagBase is globally public accessible object for table account_user_tag_base operations.
	UserTagBase = userTagBaseDao{
		internal.NewUserTagBaseDao(),
	}
)

// Fill with you ideas below.
