package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalPageUserFormDao is internal type for wrapping internal DAO implements.
type internalPageUserFormDao = *internal.PageUserFormDao

// pageUserFormDao is the data access object for table sys_page_user_form.
// You can define custom methods on it to extend its functionality as you wish.
type pageUserFormDao struct {
	internalPageUserFormDao
}

var (
	// PageUserForm is globally public accessible object for table sys_page_user_form operations.
	PageUserForm = pageUserFormDao{
		internal.NewPageUserFormDao(),
	}
)

// Fill with you ideas below.
