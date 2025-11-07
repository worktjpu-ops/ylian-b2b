package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalStoreTransportTypeDao is internal type for wrapping internal DAO implements.
type internalStoreTransportTypeDao = *internal.StoreTransportTypeDao

// storeTransportTypeDao is the data access object for table shop_store_transport_type.
// You can define custom methods on it to extend its functionality as you wish.
type storeTransportTypeDao struct {
	internalStoreTransportTypeDao
}

var (
	// StoreTransportType is globally public accessible object for table shop_store_transport_type operations.
	StoreTransportType = storeTransportTypeDao{
		internal.NewStoreTransportTypeDao(),
	}
)

// Fill with you ideas below.
