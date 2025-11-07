package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalOrderInvoiceDao is internal type for wrapping internal DAO implements.
type internalOrderInvoiceDao = *internal.OrderInvoiceDao

// orderInvoiceDao is the data access object for table trade_order_invoice.
// You can define custom methods on it to extend its functionality as you wish.
type orderInvoiceDao struct {
	internalOrderInvoiceDao
}

var (
	// OrderInvoice is globally public accessible object for table trade_order_invoice operations.
	OrderInvoice = orderInvoiceDao{
		internal.NewOrderInvoiceDao(),
	}
)

// Fill with you ideas below.
