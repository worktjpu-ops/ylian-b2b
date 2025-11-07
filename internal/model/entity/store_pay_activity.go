// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StorePayActivity is the golang structure for table store_pay_activity.
type StorePayActivity struct {
	PayActivityId int64       `json:"pay_activity_id" orm:"pay_activity_id" ` //
	StoreId       uint        `json:"store_id"        orm:"store_id"        ` //
	PaymentTypeId int         `json:"payment_type_id" orm:"payment_type_id" ` //
	CashDiscount  float64     `json:"cash_discount"   orm:"cash_discount"   ` //
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` //
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` //
}
