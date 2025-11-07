package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalMessageTemplateDao is internal type for wrapping internal DAO implements.
type internalMessageTemplateDao = *internal.MessageTemplateDao

// messageTemplateDao is the data access object for table sys_message_template.
// You can define custom methods on it to extend its functionality as you wish.
type messageTemplateDao struct {
	internalMessageTemplateDao
}

var (
	// MessageTemplate is globally public accessible object for table sys_message_template operations.
	MessageTemplate = messageTemplateDao{
		internal.NewMessageTemplateDao(),
	}
)

// Fill with you ideas below.
