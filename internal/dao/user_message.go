package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalUserMessageDao is internal type for wrapping internal DAO implements.
type internalUserMessageDao = *internal.UserMessageDao

// userMessageDao is the data access object for table account_user_message.
// You can define custom methods on it to extend its functionality as you wish.
type userMessageDao struct {
	internalUserMessageDao
}

var (
	// UserMessage is globally public accessible object for table account_user_message operations.
	UserMessage = userMessageDao{
		internal.NewUserMessageDao(),
	}
)

// Fill with you ideas below.
