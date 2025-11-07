package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserVoucherNumDao is internal type for wrapping internal DAO implements.
type internalUserVoucherNumDao = *internal.UserVoucherNumDao

// userVoucherNumDao is the data access object for table shop_user_voucher_num.
// You can define custom methods on it to extend its functionality as you wish.
type userVoucherNumDao struct {
	internalUserVoucherNumDao
}

var (
	// UserVoucherNum is globally public accessible object for table shop_user_voucher_num operations.
	UserVoucherNum = userVoucherNumDao{
		internal.NewUserVoucherNumDao(),
	}
)

// Fill with you ideas below.
