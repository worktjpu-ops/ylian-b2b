package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductAssistDao is internal type for wrapping internal DAO implements.
type internalProductAssistDao = *internal.ProductAssistDao

// productAssistDao is the data access object for table pt_product_assist.
// You can define custom methods on it to extend its functionality as you wish.
type productAssistDao struct {
	internalProductAssistDao
}

var (
	// ProductAssist is globally public accessible object for table pt_product_assist operations.
	ProductAssist = productAssistDao{
		internal.NewProductAssistDao(),
	}
)

// Fill with you ideas below.
