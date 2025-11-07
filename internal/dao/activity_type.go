package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalActivityTypeDao is internal type for wrapping internal DAO implements.
type internalActivityTypeDao = *internal.ActivityTypeDao

// activityTypeDao is the data access object for table marketing_activity_type.
// You can define custom methods on it to extend its functionality as you wish.
type activityTypeDao struct {
	internalActivityTypeDao
}

var (
	// ActivityType is globally public accessible object for table marketing_activity_type operations.
	ActivityType = activityTypeDao{
		internal.NewActivityTypeDao(),
	}
)

// Fill with you ideas below.
