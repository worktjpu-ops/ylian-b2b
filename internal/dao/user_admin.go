package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserAdminDao is internal type for wrapping internal DAO implements.
type internalUserAdminDao = *internal.UserAdminDao

// userAdminDao is the data access object for table admin_user_admin.
// You can define custom methods on it to extend its functionality as you wish.
type userAdminDao struct {
	internalUserAdminDao
}

var (
	// UserAdmin is globally public accessible object for table admin_user_admin operations.
	UserAdmin = userAdminDao{
		internal.NewUserAdminDao(),
	}
)

// Fill with you ideas below.
