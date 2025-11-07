package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductAssistIndexDao is internal type for wrapping internal DAO implements.
type internalProductAssistIndexDao = *internal.ProductAssistIndexDao

// productAssistIndexDao is the data access object for table pt_product_assist_index.
// You can define custom methods on it to extend its functionality as you wish.
type productAssistIndexDao struct {
	internalProductAssistIndexDao
}

var (
	// ProductAssistIndex is globally public accessible object for table pt_product_assist_index operations.
	ProductAssistIndex = productAssistIndexDao{
		internal.NewProductAssistIndexDao(),
	}
)

// Fill with you ideas below.
