package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserInvoiceDao is internal type for wrapping internal DAO implements.
type internalUserInvoiceDao = *internal.UserInvoiceDao

// userInvoiceDao is the data access object for table account_user_invoice.
// You can define custom methods on it to extend its functionality as you wish.
type userInvoiceDao struct {
	internalUserInvoiceDao
}

var (
	// UserInvoice is globally public accessible object for table account_user_invoice operations.
	UserInvoice = userInvoiceDao{
		internal.NewUserInvoiceDao(),
	}
)

// Fill with you ideas below.
