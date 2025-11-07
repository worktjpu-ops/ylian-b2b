package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalPageMobileNavDao is internal type for wrapping internal DAO implements.
type internalPageMobileNavDao = *internal.PageMobileNavDao

// pageMobileNavDao is the data access object for table sys_page_mobile_nav.
// You can define custom methods on it to extend its functionality as you wish.
type pageMobileNavDao struct {
	internalPageMobileNavDao
}

var (
	// PageMobileNav is globally public accessible object for table sys_page_mobile_nav operations.
	PageMobileNav = pageMobileNavDao{
		internal.NewPageMobileNavDao(),
	}
)

// Fill with you ideas below.
