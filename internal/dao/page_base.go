package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalPageBaseDao is internal type for wrapping internal DAO implements.
type internalPageBaseDao = *internal.PageBaseDao

// pageBaseDao is the data access object for table sys_page_base.
// You can define custom methods on it to extend its functionality as you wish.
type pageBaseDao struct {
	internalPageBaseDao
}

var (
	// PageBase is globally public accessible object for table sys_page_base operations.
	PageBase = pageBaseDao{
		internal.NewPageBaseDao(),
	}
)

// Fill with you ideas below.
