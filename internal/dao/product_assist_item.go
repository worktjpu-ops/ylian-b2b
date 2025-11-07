package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductAssistItemDao is internal type for wrapping internal DAO implements.
type internalProductAssistItemDao = *internal.ProductAssistItemDao

// productAssistItemDao is the data access object for table pt_product_assist_item.
// You can define custom methods on it to extend its functionality as you wish.
type productAssistItemDao struct {
	internalProductAssistItemDao
}

var (
	// ProductAssistItem is globally public accessible object for table pt_product_assist_item operations.
	ProductAssistItem = productAssistItemDao{
		internal.NewProductAssistItemDao(),
	}
)

// Fill with you ideas below.
