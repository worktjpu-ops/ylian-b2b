package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalFeedbackCategoryDao is internal type for wrapping internal DAO implements.
type internalFeedbackCategoryDao = *internal.FeedbackCategoryDao

// feedbackCategoryDao is the data access object for table sys_feedback_category.
// You can define custom methods on it to extend its functionality as you wish.
type feedbackCategoryDao struct {
	internalFeedbackCategoryDao
}

var (
	// FeedbackCategory is globally public accessible object for table sys_feedback_category operations.
	FeedbackCategory = feedbackCategoryDao{
		internal.NewFeedbackCategoryDao(),
	}
)

// Fill with you ideas below.
