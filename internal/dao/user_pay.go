package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserPayDao is internal type for wrapping internal DAO implements.
type internalUserPayDao = *internal.UserPayDao

// userPayDao is the data access object for table pay_user_pay.
// You can define custom methods on it to extend its functionality as you wish.
type userPayDao struct {
	internalUserPayDao
}

var (
	// UserPay is globally public accessible object for table pay_user_pay operations.
	UserPay = userPayDao{
		internal.NewUserPayDao(),
	}
)

// Fill with you ideas below.
