package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalFeedbackBaseDao is internal type for wrapping internal DAO implements.
type internalFeedbackBaseDao = *internal.FeedbackBaseDao

// feedbackBaseDao is the data access object for table sys_feedback_base.
// You can define custom methods on it to extend its functionality as you wish.
type feedbackBaseDao struct {
	internalFeedbackBaseDao
}

var (
	// FeedbackBase is globally public accessible object for table sys_feedback_base operations.
	FeedbackBase = feedbackBaseDao{
		internal.NewFeedbackBaseDao(),
	}
)

// Fill with you ideas below.
