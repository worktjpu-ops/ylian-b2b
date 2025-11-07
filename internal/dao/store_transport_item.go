package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalStoreTransportItemDao is internal type for wrapping internal DAO implements.
type internalStoreTransportItemDao = *internal.StoreTransportItemDao

// storeTransportItemDao is the data access object for table shop_store_transport_item.
// You can define custom methods on it to extend its functionality as you wish.
type storeTransportItemDao struct {
	internalStoreTransportItemDao
}

var (
	// StoreTransportItem is globally public accessible object for table shop_store_transport_item operations.
	StoreTransportItem = storeTransportItemDao{
		internal.NewStoreTransportItemDao(),
	}
)

// Fill with you ideas below.
