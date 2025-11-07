package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalPageModuleDao is internal type for wrapping internal DAO implements.
type internalPageModuleDao = *internal.PageModuleDao

// pageModuleDao is the data access object for table sys_page_module.
// You can define custom methods on it to extend its functionality as you wish.
type pageModuleDao struct {
	internalPageModuleDao
}

var (
	// PageModule is globally public accessible object for table sys_page_module operations.
	PageModule = pageModuleDao{
		internal.NewPageModuleDao(),
	}
)

// Fill with you ideas below.
