package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserVoucherDao is internal type for wrapping internal DAO implements.
type internalUserVoucherDao = *internal.UserVoucherDao

// userVoucherDao is the data access object for table shop_user_voucher.
// You can define custom methods on it to extend its functionality as you wish.
type userVoucherDao struct {
	internalUserVoucherDao
}

var (
	// UserVoucher is globally public accessible object for table shop_user_voucher operations.
	UserVoucher = userVoucherDao{
		internal.NewUserVoucherDao(),
	}
)

// Fill with you ideas below.
