package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserTagGroupDao is internal type for wrapping internal DAO implements.
type internalUserTagGroupDao = *internal.UserTagGroupDao

// userTagGroupDao is the data access object for table account_user_tag_group.
// You can define custom methods on it to extend its functionality as you wish.
type userTagGroupDao struct {
	internalUserTagGroupDao
}

var (
	// UserTagGroup is globally public accessible object for table account_user_tag_group operations.
	UserTagGroup = userTagGroupDao{
		internal.NewUserTagGroupDao(),
	}
)

// Fill with you ideas below.
