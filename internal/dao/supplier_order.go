package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalSupplierOrderDao is internal type for wrapping internal DAO implements.
type internalSupplierOrderDao = *internal.SupplierOrderDao

// internalSupplierOrderWrapper is an internal type alias for wrapping the common functionality.
type internalSupplierOrderWrapper = *global.CommonWrapper[*entity.SupplierOrder]

// supplierOrderDao is the data access object for table stock_supplier_order.
// You can define custom methods on it to extend its functionality as you wish.
type supplierOrderDao struct {
	internalSupplierOrderDao
	internalSupplierOrderWrapper
}

var (
	supplierOrder        = internal.NewSupplierOrderDao()
	supplierOrderWrapper = &global.CommonWrapper[*entity.SupplierOrder]{
		IDBWrapper: supplierOrder,
		Pri:        supplierOrder.Columns().PriId,
	}
	// SupplierOrder is globally public accessible object for table stock_supplier_order operations.
	SupplierOrder = supplierOrderDao{
		supplierOrder, supplierOrderWrapper,
	}
)

// Fill with you ideas below.
