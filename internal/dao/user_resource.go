package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserResourceDao is internal type for wrapping internal DAO implements.
type internalUserResourceDao = *internal.UserResourceDao

// userResourceDao is the data access object for table pay_user_resource.
// You can define custom methods on it to extend its functionality as you wish.
type userResourceDao struct {
	internalUserResourceDao
}

var (
	// UserResource is globally public accessible object for table pay_user_resource operations.
	UserResource = userResourceDao{
		internal.NewUserResourceDao(),
	}
)

// Fill with you ideas below.
