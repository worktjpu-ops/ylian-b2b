package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalSupplierOrderPaymentDao is internal type for wrapping internal DAO implements.
type internalSupplierOrderPaymentDao = *internal.SupplierOrderPaymentDao

// internalSupplierOrderPaymentWrapper is an internal type alias for wrapping the common functionality.
type internalSupplierOrderPaymentWrapper = *global.CommonWrapper[*entity.SupplierOrderPayment]

// supplierOrderPaymentDao is the data access object for table trade_supplier_order_payment.
// You can define custom methods on it to extend its functionality as you wish.
type supplierOrderPaymentDao struct {
	internalSupplierOrderPaymentDao
	internalSupplierOrderPaymentWrapper
}

var (
	supplierOrderPayment        = internal.NewSupplierOrderPaymentDao()
	supplierOrderPaymentWrapper = &global.CommonWrapper[*entity.SupplierOrderPayment]{
		IDBWrapper: supplierOrderPayment,
		Pri:        supplierOrderPayment.Columns().PayId,
	}
	// SupplierOrderPayment is globally public accessible object for table trade_supplier_order_payment operations.
	SupplierOrderPayment = supplierOrderPaymentDao{
		supplierOrderPayment,
		supplierOrderPaymentWrapper,
	}
)

// Fill with you ideas below.
