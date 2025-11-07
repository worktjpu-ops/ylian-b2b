package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalMenuBaseDao is internal type for wrapping internal DAO implements.
type internalMenuBaseDao = *internal.MenuBaseDao

// menuBaseDao is the data access object for table admin_menu_base.
// You can define custom methods on it to extend its functionality as you wish.
type menuBaseDao struct {
	internalMenuBaseDao
}

var (
	// MenuBase is globally public accessible object for table admin_menu_base operations.
	MenuBase = menuBaseDao{
		internal.NewMenuBaseDao(),
	}
)

// Fill with you ideas below.
