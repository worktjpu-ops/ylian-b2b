package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalActivityCutpriceDao is internal type for wrapping internal DAO implements.
type internalActivityCutpriceDao = *internal.ActivityCutpriceDao

// activityCutpriceDao is the data access object for table marketing_activity_cutprice.
// You can define custom methods on it to extend its functionality as you wish.
type activityCutpriceDao struct {
	internalActivityCutpriceDao
}

var (
	// ActivityCutprice is globally public accessible object for table marketing_activity_cutprice operations.
	ActivityCutprice = activityCutpriceDao{
		internal.NewActivityCutpriceDao(),
	}
)

// Fill with you ideas below.
