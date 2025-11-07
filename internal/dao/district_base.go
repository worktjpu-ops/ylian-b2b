package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDistrictBaseDao is internal type for wrapping internal DAO implements.
type internalDistrictBaseDao = *internal.DistrictBaseDao

// districtBaseDao is the data access object for table sys_district_base.
// You can define custom methods on it to extend its functionality as you wish.
type districtBaseDao struct {
	internalDistrictBaseDao
}

var (
	// DistrictBase is globally public accessible object for table sys_district_base operations.
	DistrictBase = districtBaseDao{
		internal.NewDistrictBaseDao(),
	}
)

// Fill with you ideas below.
