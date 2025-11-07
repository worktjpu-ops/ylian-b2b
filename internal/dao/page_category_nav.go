package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalPageCategoryNavDao is internal type for wrapping internal DAO implements.
type internalPageCategoryNavDao = *internal.PageCategoryNavDao

// pageCategoryNavDao is the data access object for table sys_page_category_nav.
// You can define custom methods on it to extend its functionality as you wish.
type pageCategoryNavDao struct {
	internalPageCategoryNavDao
}

var (
	// PageCategoryNav is globally public accessible object for table sys_page_category_nav operations.
	PageCategoryNav = pageCategoryNavDao{
		internal.NewPageCategoryNavDao(),
	}
)

// Fill with you ideas below.
