// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StocktakingBase is the golang structure for table stocktaking_base.
type StocktakingBase struct {
	AuditId                string      `json:"audit_id"                 orm:"audit_id"                 ` // 库存盘点编号
	WarehouseId            int         `json:"warehouse_id"             orm:"warehouse_id"             ` // 仓库编号
	WarehouseAmount        float64     `json:"warehouse_amount"         orm:"warehouse_amount"         ` // 库存金额
	AuditAmount            float64     `json:"audit_amount"             orm:"audit_amount"             ` // 盘点金额
	DifferenceProfitAmount float64     `json:"difference_profit_amount" orm:"difference_profit_amount" ` // 盈亏金额
	AuditStatus            int         `json:"audit_status"             orm:"audit_status"             ` // 审核状态：0-待审核，1-已审核，2-已作废
	AuditRemark            string      `json:"audit_remark"             orm:"audit_remark"             ` // 备注
	StoreId                int64       `json:"store_id"                 orm:"store_id"                 ` // 所属店铺
	CreatorUserId          int64       `json:"creator_user_id"          orm:"creator_user_id"          ` // 制单人
	AuditUserId            int64       `json:"audit_user_id"            orm:"audit_user_id"            ` // 审核人
	CreatedAt              *gtime.Time `json:"created_at"               orm:"created_at"               ` //
	UpdatedAt              *gtime.Time `json:"updated_at"               orm:"updated_at"               ` //
}
