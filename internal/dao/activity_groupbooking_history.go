package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalActivityGroupbookingHistoryDao is internal type for wrapping internal DAO implements.
type internalActivityGroupbookingHistoryDao = *internal.ActivityGroupbookingHistoryDao

// activityGroupbookingHistoryDao is the data access object for table marketing_activity_groupbooking_history.
// You can define custom methods on it to extend its functionality as you wish.
type activityGroupbookingHistoryDao struct {
	internalActivityGroupbookingHistoryDao
}

var (
	// ActivityGroupbookingHistory is globally public accessible object for table marketing_activity_groupbooking_history operations.
	ActivityGroupbookingHistory = activityGroupbookingHistoryDao{
		internal.NewActivityGroupbookingHistoryDao(),
	}
)

// Fill with you ideas below.
