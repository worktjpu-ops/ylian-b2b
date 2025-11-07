package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserCartDao is internal type for wrapping internal DAO implements.
type internalUserCartDao = *internal.UserCartDao

// userCartDao is the data access object for table trade_user_cart.
// You can define custom methods on it to extend its functionality as you wish.
type userCartDao struct {
	internalUserCartDao
}

var (
	// UserCart is globally public accessible object for table trade_user_cart operations.
	UserCart = userCartDao{
		internal.NewUserCartDao(),
	}
)

// Fill with you ideas below.
