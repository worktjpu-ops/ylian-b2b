package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalYeepayMerchantDao is internal type for wrapping internal DAO implements.
type internalYeepayMerchantDao = *internal.YeepayMerchantDao

// internalYeepayMerchantWrapper is an internal type alias for wrapping the common functionality.
type internalYeepayMerchantWrapper = *global.CommonWrapper[*entity.YeepayMerchant]

// yeepayMerchantDao is the data access object for table pay_yeepay_merchant.
// You can define custom methods on it to extend its functionality as you wish.
type yeepayMerchantDao struct {
	internalYeepayMerchantDao
	internalYeepayMerchantWrapper
}

var (
	yeepayMerchant        = internal.NewYeepayMerchantDao()
	yeepayMerchantWrapper = &global.CommonWrapper[*entity.YeepayMerchant]{
		IDBWrapper: yeepayMerchant,
		Pri:        yeepayMerchant.Columns().MerId,
	}
	// YeepayMerchant is globally public accessible object for table pay_yeepay_merchant operations.
	YeepayMerchant = yeepayMerchantDao{
		yeepayMerchant,
		yeepayMerchantWrapper,
	}
)

// Fill with you ideas below.
