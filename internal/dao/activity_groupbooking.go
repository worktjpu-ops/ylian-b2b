package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalActivityGroupbookingDao is internal type for wrapping internal DAO implements.
type internalActivityGroupbookingDao = *internal.ActivityGroupbookingDao

// activityGroupbookingDao is the data access object for table marketing_activity_groupbooking.
// You can define custom methods on it to extend its functionality as you wish.
type activityGroupbookingDao struct {
	internalActivityGroupbookingDao
}

var (
	// ActivityGroupbooking is globally public accessible object for table marketing_activity_groupbooking operations.
	ActivityGroupbooking = activityGroupbookingDao{
		internal.NewActivityGroupbookingDao(),
	}
)

// Fill with you ideas below.
