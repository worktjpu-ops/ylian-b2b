package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductItemSeqDao is internal type for wrapping internal DAO implements.
type internalProductItemSeqDao = *internal.ProductItemSeqDao

// productItemSeqDao is the data access object for table pt_product_item_seq.
// You can define custom methods on it to extend its functionality as you wish.
type productItemSeqDao struct {
	internalProductItemSeqDao
}

var (
	// ProductItemSeq is globally public accessible object for table pt_product_item_seq operations.
	ProductItemSeq = productItemSeqDao{
		internal.NewProductItemSeqDao(),
	}
)

// Fill with you ideas below.
