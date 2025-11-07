package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalMaterialBaseDao is internal type for wrapping internal DAO implements.
type internalMaterialBaseDao = *internal.MaterialBaseDao

// materialBaseDao is the data access object for table sys_material_base.
// You can define custom methods on it to extend its functionality as you wish.
type materialBaseDao struct {
	internalMaterialBaseDao
}

var (
	// MaterialBase is globally public accessible object for table sys_material_base operations.
	MaterialBase = materialBaseDao{
		internal.NewMaterialBaseDao(),
	}
)

// Fill with you ideas below.
