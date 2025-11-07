package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalFeedbackTypeDao is internal type for wrapping internal DAO implements.
type internalFeedbackTypeDao = *internal.FeedbackTypeDao

// feedbackTypeDao is the data access object for table sys_feedback_type.
// You can define custom methods on it to extend its functionality as you wish.
type feedbackTypeDao struct {
	internalFeedbackTypeDao
}

var (
	// FeedbackType is globally public accessible object for table sys_feedback_type operations.
	FeedbackType = feedbackTypeDao{
		internal.NewFeedbackTypeDao(),
	}
)

// Fill with you ideas below.
