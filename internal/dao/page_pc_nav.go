package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalPagePcNavDao is internal type for wrapping internal DAO implements.
type internalPagePcNavDao = *internal.PagePcNavDao

// pagePcNavDao is the data access object for table sys_page_pc_nav.
// You can define custom methods on it to extend its functionality as you wish.
type pagePcNavDao struct {
	internalPagePcNavDao
}

var (
	// PagePcNav is globally public accessible object for table sys_page_pc_nav operations.
	PagePcNav = pagePcNavDao{
		internal.NewPagePcNavDao(),
	}
)

// Fill with you ideas below.
