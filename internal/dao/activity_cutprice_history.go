package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalActivityCutpriceHistoryDao is internal type for wrapping internal DAO implements.
type internalActivityCutpriceHistoryDao = *internal.ActivityCutpriceHistoryDao

// activityCutpriceHistoryDao is the data access object for table marketing_activity_cutprice_history.
// You can define custom methods on it to extend its functionality as you wish.
type activityCutpriceHistoryDao struct {
	internalActivityCutpriceHistoryDao
}

var (
	// ActivityCutpriceHistory is globally public accessible object for table marketing_activity_cutprice_history operations.
	ActivityCutpriceHistory = activityCutpriceHistoryDao{
		internal.NewActivityCutpriceHistoryDao(),
	}
)

// Fill with you ideas below.
